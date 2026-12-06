// Package agents implements the Mode B autonomous ReAct agent with an
// isolated, path-confined sandbox workspace.
package agents

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"judge/internal/config"
)

var dangerousCommands = []string{
	"rm -rf /", "mkfs", "dd if=/dev/zero", ":(){ :|:& };:",
	"> /dev/sda", "chmod -R 777 /", "shutdown", "reboot",
	"rm -rf ~", "rm -rf $HOME", "> /etc/", "chmod 777 /",
}

// bwrapPath returns the bubblewrap binary if it exists AND works on this
// machine (unprivileged user namespaces can be disabled by the distro).
// Empty string means fall back to a scrubbed-environment shell.
var bwrapPath = sync.OnceValue(func() string {
	p, err := exec.LookPath("bwrap")
	if err != nil {
		return ""
	}
	probe := exec.Command(p, "--die-with-parent", "--ro-bind", "/", "/", "true")
	if err := probe.Run(); err != nil {
		return ""
	}
	return p
})

// scrubbedEnv is the only environment an agent command may see.
func scrubbedEnv(workspace string) []string {
	return []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + workspace,
		"LANG=C.UTF-8",
		"LC_ALL=C.UTF-8",
		"TMPDIR=" + workspace,
	}
}

// Sandbox is an isolated directory structure and safe command execution
// environment for a single agent run.
type Sandbox struct {
	sessionID string
	baseDir   string
	workspace string
	logsDir   string
	outputDir string
}

func NewSandbox(sessionID, modelID string) *Sandbox {
	var b strings.Builder
	for _, c := range modelID {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteRune(c)
		} else {
			b.WriteByte('_')
		}
	}
	base := filepath.Join(config.SessionsDir, sessionID, b.String())
	s := &Sandbox{
		sessionID: sessionID,
		baseDir:   base,
		workspace: filepath.Join(base, "workspace"),
		logsDir:   filepath.Join(base, "logs"),
		outputDir: filepath.Join(base, "output"),
	}
	for _, d := range []string{s.workspace, s.logsDir, s.outputDir} {
		_ = os.MkdirAll(d, 0o755)
	}
	return s
}

func (s *Sandbox) WorkspaceDir() string { return s.workspace }

// ResolveSafePath resolves path and ensures it remains confined inside workspace.
// The check is done both lexically and component-by-component: a symlink inside
// the workspace pointing outside would otherwise pass a plain prefix check.
func (s *Sandbox) ResolveSafePath(rel string) (string, error) {
	if rel == "" {
		rel = "."
	}
	target := filepath.Clean(filepath.Join(s.workspace, rel))
	wsAbs, _ := filepath.Abs(s.workspace)
	tAbs, _ := filepath.Abs(target)
	if tAbs != wsAbs && !strings.HasPrefix(tAbs, wsAbs+string(os.PathSeparator)) {
		return "", fmt.Errorf("Access denied: Path traversal attempted outside workspace: %s", rel)
	}
	if relp, err := filepath.Rel(wsAbs, tAbs); err == nil && relp != "." {
		cur := wsAbs
		for _, part := range strings.Split(relp, string(os.PathSeparator)) {
			if part == "" || part == "." {
				continue
			}
			cur = filepath.Join(cur, part)
			fi, err := os.Lstat(cur)
			if err != nil {
				break // remaining components do not exist yet
			}
			if fi.Mode()&os.ModeSymlink != 0 {
				return "", fmt.Errorf("Access denied: symlink component in path: %s", rel)
			}
		}
	}
	return tAbs, nil
}

func (s *Sandbox) WriteFile(rel, content string) (map[string]interface{}, error) {
	target, err := s.ResolveSafePath(rel)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		return nil, err
	}
	fileRel, _ := filepath.Rel(s.workspace, target)
	return map[string]interface{}{"status": "success", "file": fileRel, "bytes": len(content)}, nil
}

func (s *Sandbox) ReadFile(rel string) (map[string]interface{}, error) {
	target, err := s.ResolveSafePath(rel)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(target)
	if err != nil || fi.IsDir() {
		return nil, fmt.Errorf("File not found: %s", rel)
	}
	content, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	fileRel, _ := filepath.Rel(s.workspace, target)
	return map[string]interface{}{"status": "success", "file": fileRel, "content": string(content)}, nil
}

func (s *Sandbox) EditFile(rel, targetStr, replacement string) (map[string]interface{}, error) {
	res, err := s.ReadFile(rel)
	if err != nil {
		return nil, err
	}
	content := res["content"].(string)
	if !strings.Contains(content, targetStr) {
		return nil, fmt.Errorf("Target string not found in %s", rel)
	}
	target, err := s.ResolveSafePath(rel)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(target, []byte(strings.Replace(content, targetStr, replacement, 1)), 0o644); err != nil {
		return nil, err
	}
	fileRel, _ := filepath.Rel(s.workspace, target)
	return map[string]interface{}{"status": "success", "file": fileRel}, nil
}

func (s *Sandbox) ListDir(rel string) []string {
	target, err := s.ResolveSafePath(rel)
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return []string{}
	}
	items := []string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		items = append(items, name)
	}
	return items
}

// ExecuteCommand runs a shell command with a timeout. When bubblewrap is
// available the command runs in a real sandbox (no network, read-only system
// dirs, only the workspace writable); otherwise it runs with a scrubbed
// environment and a fixed working directory.
func (s *Sandbox) ExecuteCommand(command string, timeout time.Duration) (map[string]interface{}, error) {
	for _, dangerous := range dangerousCommands {
		if strings.Contains(command, dangerous) {
			return nil, fmt.Errorf("Command blocked by safety policy: %s", command)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var proc *exec.Cmd
	if bwrap := bwrapPath(); bwrap != "" {
		args := []string{
			"--die-with-parent", "--unshare-net", "--unshare-pid",
			"--ro-bind", "/usr", "/usr",
			"--ro-bind", "/bin", "/bin",
			"--ro-bind", "/lib", "/lib",
			"--ro-bind-try", "/lib64", "/lib64",
			"--ro-bind-try", "/etc/ssl", "/etc/ssl",
			"--proc", "/proc",
			"--dev", "/dev",
			"--tmpfs", "/tmp",
			"--bind", s.workspace, "/work",
			"--chdir", "/work",
			"bash", "--noprofile", "--norc", "-c", command,
		}
		proc = exec.CommandContext(ctx, bwrap, args...)
	} else {
		proc = exec.CommandContext(ctx, "bash", "--noprofile", "--norc", "-c", command)
	}
	proc.Dir = s.workspace
	proc.Env = scrubbedEnv(s.workspace)
	var stdout, stderr strings.Builder
	proc.Stdout = &stdout
	proc.Stderr = &stderr

	err := proc.Run()
	timedOut := ctx.Err() != nil

	exitCode := 0
	if timedOut {
		exitCode = -1
	} else if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	}

	logEntry := fmt.Sprintf("COMMAND: %s\nEXIT: %d\n--- STDOUT ---\n%s\n--- STDERR ---\n%s",
		command, exitCode, stdout.String(), stderr.String())
	if timedOut {
		logEntry = fmt.Sprintf("COMMAND: %s\nTIMED OUT after %s", command, timeout)
	}
	_ = os.WriteFile(
		filepath.Join(s.logsDir, fmt.Sprintf("cmd_%d.log", time.Now().UnixNano())),
		[]byte(logEntry), 0o644)

	if timedOut {
		return map[string]interface{}{
			"exit_code": -1,
			"stdout":    "",
			"stderr":    fmt.Sprintf("Command timed out after %s", timeout),
			"timed_out": true,
		}, nil
	}

	return map[string]interface{}{
		"exit_code": exitCode,
		"stdout":    truncate(stdout.String(), 3000),
		"stderr":    truncate(stderr.String(), 3000),
		"timed_out": false,
	}, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		s = s[:n]
		for len(s) > 0 && !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	return s
}

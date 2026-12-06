package benchmarks

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// Verifier provides deterministic, programmatic verification for benchmark tasks.
type Verifier struct{}

var codeBlockRe = regexp.MustCompile("(?s)```[a-zA-Z0-9]*\\s*(.*?)\\s*```")
var gsm8kHashRe = regexp.MustCompile(`####\s*([$]?\s*[-+]?[0-9,]*\.?[0-9]+)`)
var numberRe = regexp.MustCompile(`[-+]?[0-9,]*\.?[0-9]+`)
var wordRe = regexp.MustCompile(`\b\w+\b`)
var digitRe = regexp.MustCompile(`\d`)
var answerLetterRe = regexp.MustCompile(`(?i:(?:option|choice))\s*(?:is)?\s*[:*)]?\s*([A-D])\b`)
var boldLetterRe = regexp.MustCompile(`\*\*([A-D])\*\*`)
var parenLetterRe = regexp.MustCompile(`\b([A-D])\)`)
var loneLetterRe = regexp.MustCompile(`(?m)^\s*([A-D])\s*$`)

// verifierBwrap returns bubblewrap if it exists and works on this machine.
var verifierBwrap = sync.OnceValue(func() string {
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

// VerifyHumanEval extracts Python code from the response and runs it against
// the task's test assertions in an isolated subprocess.
//
// Isolation: no network, read-only system dirs, only the temp dir writable
// (bubblewrap when available), scrubbed environment (no API keys) and CPU/
// memory limits. A pass requires the sentinel printed AFTER the assertions,
// so candidate code calling sys.exit(0) cannot fake success.
// bypassRe flags code that is only trying to short-circuit verification
// (reading the runner script for the sentinel, exiting before assertions,
// or opening files/network). This is defense-in-depth: bubblewrap containment
// is the real boundary; a determined adversarial model can still attempt
// same-process tricks, so benchmark runs are not a security boundary.
var bypassRe = regexp.MustCompile(`\b(os\._exit|sys\.exit|SystemExit|sys\.argv|__file__|open\s*\(|exec\s*\(|eval\s*\(|builtins\.|importlib|inspect\.|io\.FileIO|pathlib|fileinput|pkgutil|subprocess|socket\.|os\.popen|os\.system|os\.spawn|os\.exec)`)
var explicitAnswerRe = regexp.MustCompile(`(?i:answer)\b[^.\n]{0,40}\b([A-D])\b`)

func (Verifier) VerifyHumanEval(responseText, testCode string) (bool, string) {
	codeToTest := extractLastCodeBlock(responseText)
	if codeToTest == "" {
		codeToTest = responseText
	}
	if m := bypassRe.FindString(codeToTest); m != "" {
		return false, "Rejected: candidate code attempts to bypass assertions (" + m + ")"
	}

	tok := make([]byte, 8)
	if _, err := rand.Read(tok); err != nil {
		return false, "Execution error: " + err.Error()
	}
	sentinel := "__JUDGE_PASS_" + hex.EncodeToString(tok) + "__"

	fullScript := codeToTest + "\n\n" + testCode + "\n\nprint('" + sentinel + "')\n"

	dir, err := os.MkdirTemp("", "judge_humaneval_*")
	if err != nil {
		return false, "Execution error: " + err.Error()
	}
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "solution_test.py")
	if err := os.WriteFile(script, []byte(fullScript), 0o644); err != nil {
		return false, "Execution error: " + err.Error()
	}

	ctx, cancel := timeoutContext(verifierTimeout)
	defer cancel()

	// ulimit wrapper protects the host from memory/cpu exhaustion.
	const runScript = `ulimit -v 1048576 2>/dev/null; ulimit -t 30 2>/dev/null; exec python3 -I -B "$0"`
	env := []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + dir, "LANG=C.UTF-8", "TMPDIR=" + dir}

	var proc *exec.Cmd
	if bwrap := verifierBwrap(); bwrap != "" {
		args := []string{
			"--die-with-parent", "--unshare-net", "--unshare-pid",
			"--ro-bind", "/usr", "/usr",
			"--ro-bind", "/bin", "/bin",
			"--ro-bind", "/lib", "/lib",
			"--ro-bind-try", "/lib64", "/lib64",
			"--ro-bind-try", "/usr/local", "/usr/local",
			"--proc", "/proc",
			"--dev", "/dev",
			"--tmpfs", "/tmp",
			"--bind", dir, "/work",
			"--chdir", "/work",
			"bash", "--noprofile", "--norc", "-c", runScript, "/work/solution_test.py",
		}
		proc = exec.CommandContext(ctx, bwrap, args...)
	} else {
		proc = exec.CommandContext(ctx, "bash", "--noprofile", "--norc", "-c", runScript, script)
	}
	proc.Dir = dir
	proc.Env = env

	var stdout, stderr bytes.Buffer
	proc.Stdout = &stdout
	proc.Stderr = &stderr

	err = proc.Run()
	if ctx.Err() != nil {
		return false, "Execution timed out (possible infinite loop)"
	}
	if err == nil && strings.Contains(stdout.String(), sentinel) {
		return true, "Unit tests passed: All assertions verified."
	}
	msg := stderr.String()
	if msg == "" {
		msg = stdout.String()
	}
	msg = strings.TrimSpace(msg)
	if len(msg) > 300 {
		msg = truncateUTF8(msg, 300)
	}
	if err == nil {
		return false, "Unit tests did not run to completion (assertions skipped): " + msg
	}
	return false, "Unit test failed: " + msg
}

// extractLastCodeBlock prefers the last block containing a definition/class
// (a solution) over trailing usage snippets ("from solution import add").
func extractLastCodeBlock(text string) string {
	matches := codeBlockRe.FindAllStringSubmatch(text, -1)
	lastDef, lastAny := "", ""
	for _, m := range matches {
		candidate := strings.TrimSpace(m[1])
		if candidate == "" {
			continue
		}
		lastAny = candidate
		if strings.Contains(candidate, "def ") || strings.Contains(candidate, "class ") {
			lastDef = candidate
		}
	}
	if lastDef != "" {
		return lastDef
	}
	return lastAny
}

// VerifyGSM8K extracts and normalizes the final numeric answer (the LAST
// #### marker wins when a model repeats the answer).
func (Verifier) VerifyGSM8K(responseText string, expected float64) (bool, string) {
	if ms := gsm8kHashRe.FindAllStringSubmatch(responseText, -1); len(ms) > 0 {
		m := ms[len(ms)-1]
		raw := strings.NewReplacer("$", "", ",", "").Replace(strings.TrimSpace(m[1]))
		if val, err := strconv.ParseFloat(raw, 64); err == nil {
			if abs(val-expected) < 0.05 {
				return true, fmt.Sprintf("Exact match: %v == %v", val, expected)
			}
			return false, fmt.Sprintf("Extracted final answer %v does not match expected %v", val, expected)
		}
	}

	// Prefer the last number on the final non-empty line (answers usually end
	// the response); fall back to the last number anywhere.
	check := func(nums []string) (bool, string, bool) {
		if len(nums) == 0 {
			return false, "", false
		}
		last := strings.ReplaceAll(nums[len(nums)-1], ",", "")
		val, err := strconv.ParseFloat(last, 64)
		if err != nil {
			return false, "", false
		}
		if abs(val-expected) < 0.05 {
			return true, fmt.Sprintf("Found matching numeric result: %v", val), true
		}
		return false, fmt.Sprintf("Final number %v != expected %v", val, expected), true
	}
	if lines := nonEmptyLines(responseText); len(lines) > 0 {
		if ok, msg, found := check(numberRe.FindAllString(lines[len(lines)-1], -1)); found {
			return ok, msg
		}
	}
	if ok, msg, found := check(numberRe.FindAllString(responseText, -1)); found {
		return ok, msg
	}
	return false, fmt.Sprintf("Could not extract numeric answer matching %v", expected)
}

// VerifyMMLU verifies the selected multiple-choice letter (A-D). The LAST
// explicit answer wins, so restating the option list earlier does not flip
// the grade.
func (Verifier) VerifyMMLU(responseText, expectedLetter string) (bool, string) {
	// Strip Markdown emphasis so "**Answer:** C" formats grade like plain text.
	clean := strings.NewReplacer("**", "", "*", "", "`", "").Replace(strings.TrimSpace(responseText))
	expected := strings.ToUpper(strings.TrimSpace(expectedLetter))

	chosen := lastMMLULetter(clean)
	if chosen == "" {
		return false, fmt.Sprintf("Could not determine choice; expected %s", expected)
	}
	if chosen == expected {
		return true, fmt.Sprintf("Correct choice selected: %s", chosen)
	}
	return false, fmt.Sprintf("Selected %s, expected %s", chosen, expected)
}

func lastMMLULetter(text string) string {
	pick := func(re *regexp.Regexp, idx int, trim bool) string {
		found := ""
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if idx < len(m) && strings.TrimSpace(m[idx]) != "" {
				found = m[idx]
			}
		}
		if trim {
			found = strings.TrimSpace(found)
		}
		return found
	}
	// Explicit "answer ... X" statements win first so a distractor mentioned
	// after the answer ("answer is C. Option A is incorrect") cannot flip it.
	// Option/choice mentions come before bold/lone letters so a vertical option
	// list ("A\nB\nC\nD") cannot hijack the grade.
	for _, re := range []*regexp.Regexp{explicitAnswerRe, answerLetterRe, parenLetterRe, boldLetterRe, loneLetterRe} {
		if v := pick(re, 1, true); v != "" {
			return strings.ToUpper(v)
		}
	}
	return ""
}

// VerifyIFEval verifies strict formatting, structural and negative constraints.
func (Verifier) VerifyIFEval(responseText string, rules map[string]interface{}) (bool, string) {
	text := strings.TrimSpace(responseText)

	if v, ok := rules["no_letter"]; ok {
		target := strings.ToLower(fmt.Sprintf("%v", v))
		if target != "" && strings.Contains(strings.ToLower(text), target) {
			count := strings.Count(strings.ToLower(text), target)
			return false, fmt.Sprintf("Constraint violated: Found forbidden letter '%s' %d time(s)", target, count)
		}
	}

	if raw, ok := rules["sentence_count"]; ok {
		expected := toInt(raw)
		sentences := splitSentences(text)
		if len(sentences) != expected {
			return false, fmt.Sprintf("Constraint violated: Expected %d sentence(s), got %d", expected, len(sentences))
		}
	}

	if prefix, ok := rules["line_prefix"]; ok {
		p := fmt.Sprintf("%v", prefix)
		lines := nonEmptyLines(text)
		if len(lines) == 0 {
			return false, "Constraint violated: response is empty"
		}
		for i, line := range lines {
			if !strings.HasPrefix(line, p) {
				return false, fmt.Sprintf("Constraint violated on line %d: Missing prefix '%s'", i+1, p)
			}
		}
	}

	if raw, ok := rules["line_count"]; ok {
		expected := toInt(raw)
		lines := nonEmptyLines(text)
		if len(lines) != expected {
			return false, fmt.Sprintf("Constraint violated: Expected %d lines, got %d", expected, len(lines))
		}
	}

	if ch, ok := rules["forbidden_char"]; ok {
		c := fmt.Sprintf("%v", ch)
		if strings.Contains(text, c) {
			return false, fmt.Sprintf("Constraint violated: Contains forbidden character '%s'", c)
		}
	}

	// required_keys implies a JSON check even if raw_json wasn't set explicitly.
	if toBool(rules["raw_json"]) || rules["required_keys"] != nil {
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(text), &parsed); err != nil {
			return false, fmt.Sprintf("Constraint violated: Output is not raw JSON (%v)", err)
		} // required_keys may be []string (built in code) or []interface{}
		// (decoded from JSON); support both so the constraint actually runs.
		switch keys := rules["required_keys"].(type) {
		case []string:
			for _, k := range keys {
				if _, present := parsed[k]; !present {
					return false, fmt.Sprintf("JSON missing required key '%s'", k)
				}
			}
		case []interface{}:
			for _, k := range keys {
				key := fmt.Sprintf("%v", k)
				if _, present := parsed[key]; !present {
					return false, fmt.Sprintf("JSON missing required key '%s'", key)
				}
			}
		}
	}

	words := strings.Fields(text)
	if raw, ok := rules["word_count_min"]; ok {
		min := toInt(raw)
		if len(words) < min {
			return false, fmt.Sprintf("Word count %d is below minimum %d", len(words), min)
		}
	}
	if raw, ok := rules["word_count_max"]; ok {
		max := toInt(raw)
		if len(words) > max {
			return false, fmt.Sprintf("Word count %d exceeds maximum %d", len(words), max)
		}
	}

	if toBool(rules["no_digits"]) && digitRe.MatchString(text) {
		return false, "Constraint violated: Contains numbers/digits"
	}

	return true, "All instruction constraints strictly followed."
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}

func toBool(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func nonEmptyLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if s := strings.TrimSpace(l); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// splitSentences splits on ., ! and ? like the Python re.split(r"[.!?]+", ...).
func splitSentences(text string) []string {
	var out []string
	current := strings.Builder{}
	for _, r := range text {
		if r == '.' || r == '!' || r == '?' {
			if s := strings.TrimSpace(current.String()); s != "" {
				out = append(out, s)
			}
			current.Reset()
		} else {
			current.WriteRune(r)
		}
	}
	if s := strings.TrimSpace(current.String()); s != "" {
		out = append(out, s)
	}
	return out
}

func truncateUTF8(s string, n int) string {
	if len(s) > n {
		s = s[:n]
		for len(s) > 0 && !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	return s
}

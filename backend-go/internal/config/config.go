// Package config manages paths and runtime configuration for Judge.
package config

import (
	"os"
	"path/filepath"
)

var (
	BaseDir = projectRoot()
	DataDir = envOr("JUDGE_DATA_DIR", filepath.Join(BaseDir, "data"))
	DBPath  = filepath.Join(DataDir, "judge.db")

	SessionsDir    = filepath.Join(DataDir, "sessions")
	AttachmentsDir = filepath.Join(DataDir, "attachments")
	KeystorePath   = filepath.Join(DataDir, ".keystore.enc")
)

func init() {
	for _, d := range []string{DataDir, SessionsDir, AttachmentsDir} {
		_ = os.MkdirAll(d, 0o755)
	}
}

// projectRoot walks up from the executable (or working directory) to the repo
// root, identified by the presence of the frontend directory.
func projectRoot() string {
	// Prefer the working directory (dev flow: backend-go/judge run from repo root or backend-go).
	candidates := []string{}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Dir(exe))
	}
	for _, start := range candidates {
		dir := start
		for i := 0; i < 6; i++ {
			if dirExists(filepath.Join(dir, "frontend")) || dirExists(filepath.Join(dir, "backend-go")) {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	// Fallback: working directory
	wd, _ := os.Getwd()
	return wd
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

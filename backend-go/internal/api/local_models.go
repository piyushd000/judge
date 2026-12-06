package api

import (
	"io"
	"net/http"
	urlpkg "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"judge/internal/config"
)

// LocalModel represents a model downloaded from Hugging Face or a direct URL.
type LocalModel struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	URL        string  `json:"url"`
	Path       string  `json:"path"`
	SizeBytes  int64   `json:"size_bytes"`
	Downloaded int64   `json:"downloaded_bytes"`
	Progress   float64 `json:"progress"`
	Status     string  `json:"status"` // "downloading" | "ready" | "running" | "error"
	Endpoint   string  `json:"endpoint,omitempty"`
	Error      string  `json:"error,omitempty"`
}

var (
	localModelsMu sync.RWMutex
	localModels   = map[string]*LocalModel{}
	llamaCmdMu    sync.Mutex
	llamaCmd      *exec.Cmd
	runningID     string
)

// ListLocalModels GET /api/models/local
func ListLocalModels(w http.ResponseWriter, r *http.Request) {
	localModelsMu.RLock()
	defer localModelsMu.RUnlock()
	list := make([]*LocalModel, 0, len(localModels))
	for _, m := range localModels {
		copyM := *m
		list = append(list, &copyM)
	}
	writeJSON(w, 200, list)
}

// DownloadLocalModel POST /api/models/download
func DownloadLocalModel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL  string `json:"url"`
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.URL) == "" {
		apiError(w, 400, "Model URL is required")
		return
	}
	rawURL := strings.TrimSpace(req.URL)
	if parsed, err := urlpkg.Parse(rawURL); err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		apiError(w, 400, "Model URL must be an http(s) URL")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		parts := strings.Split(strings.TrimRight(req.URL, "/"), "/")
		name = parts[len(parts)-1]
		if name == "" {
			name = "local-model.gguf"
		}
	}
	// Sanitize the file name: the download must never escape the models dir.
	name = filepath.Base(name)
	if name == "" || name == "." || name == string(os.PathSeparator) {
		apiError(w, 400, "Invalid model file name")
		return
	}

	id := newUUID()
	modelsDir := filepath.Join(config.DataDir, "models")
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		apiError(w, 500, "Failed to create models directory")
		return
	}
	// Prefix with the download id: two downloads with the same file name must
	// never truncate each other, and delete removes only its own file.
	destPath := filepath.Join(modelsDir, id+"_"+name)
	if !strings.HasPrefix(destPath, modelsDir+string(os.PathSeparator)) {
		apiError(w, 400, "Invalid model file name")
		return
	}

	m := &LocalModel{
		ID:     id,
		Name:   name,
		URL:    req.URL,
		Path:   destPath,
		Status: "downloading",
	}

	localModelsMu.Lock()
	localModels[id] = m
	localModelsMu.Unlock()

	go func() {
		// No total download timeout (multi-GB models on slow links); fail fast
		// only when the server stops responding to the request itself.
		client := &http.Client{Transport: &http.Transport{ResponseHeaderTimeout: 60 * time.Second}}
		resp, err := client.Get(rawURL)
		if err != nil {
			localModelsMu.Lock()
			m.Status = "error"
			m.Error = err.Error()
			localModelsMu.Unlock()
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			localModelsMu.Lock()
			m.Status = "error"
			m.Error = resp.Status
			localModelsMu.Unlock()
			return
		}

		f, err := os.Create(destPath)
		if err != nil {
			localModelsMu.Lock()
			m.Status = "error"
			m.Error = err.Error()
			localModelsMu.Unlock()
			return
		}
		defer f.Close()

		localModelsMu.Lock()
		m.SizeBytes = resp.ContentLength
		localModelsMu.Unlock()

		buf := make([]byte, 32*1024)
		var total int64
		for {
			n, readErr := resp.Body.Read(buf)
			if n > 0 {
				if _, wErr := f.Write(buf[:n]); wErr != nil {
					localModelsMu.Lock()
					m.Status = "error"
					m.Error = wErr.Error()
					localModelsMu.Unlock()
					return
				}
				total += int64(n)
				localModelsMu.Lock()
				m.Downloaded = total
				if m.SizeBytes > 0 {
					m.Progress = float64(total) / float64(m.SizeBytes) * 100
				}
				localModelsMu.Unlock()
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				localModelsMu.Lock()
				m.Status = "error"
				m.Error = readErr.Error()
				localModelsMu.Unlock()
				return
			}
		}

		localModelsMu.Lock()
		m.Progress = 100
		m.Status = "ready"
		localModelsMu.Unlock()
	}()

	localModelsMu.Lock()
	copyM := *m
	localModelsMu.Unlock()
	writeJSON(w, 202, copyM)
}

// DeleteLocalModel DELETE /api/models/local/{id}
func DeleteLocalModel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	localModelsMu.Lock()
	m, ok := localModels[id]
	if ok && m.Status == "downloading" {
		localModelsMu.Unlock()
		apiError(w, 409, "Model is still downloading")
		return
	}
	if ok {
		modelsDir := filepath.Join(config.DataDir, "models")
		// Only delete paths that live inside the models directory.
		clean := filepath.Clean(m.Path)
		if strings.HasPrefix(clean, modelsDir+string(os.PathSeparator)) {
			_ = os.Remove(clean)
		}
		delete(localModels, id)
	}
	localModelsMu.Unlock()
	writeJSON(w, 200, map[string]string{"deleted": id})
}

// StartLocalModel POST /api/models/local/{id}/start
func StartLocalModel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	localModelsMu.RLock()
	m, ok := localModels[id]
	localModelsMu.RUnlock()
	if !ok {
		apiError(w, 404, "Local model not found")
		return
	}
	if m.Status != "ready" {
		apiError(w, 400, "Model is not ready (status: "+m.Status+")")
		return
	}

	llamaCmdMu.Lock()
	defer llamaCmdMu.Unlock()

	if llamaCmd != nil && llamaCmd.Process != nil {
		_ = llamaCmd.Process.Kill()
		llamaCmd = nil
		localModelsMu.Lock()
		if prev, exists := localModels[runningID]; exists {
			prev.Status = "ready"
			prev.Endpoint = ""
		}
		localModelsMu.Unlock()
	}

	bin, err := exec.LookPath("llama-server")
	if err != nil {
		apiError(w, 500, "llama-server not found in PATH")
		return
	}

	cmd := exec.Command(bin, "-m", m.Path, "--port", "8081")
	if err := cmd.Start(); err != nil {
		apiError(w, 500, "Failed to start llama-server: "+err.Error())
		return
	}

	llamaCmd = cmd
	runningID = id

	localModelsMu.Lock()
	m.Status = "running"
	m.Endpoint = "http://127.0.0.1:8081/v1"
	copyM := *m
	localModelsMu.Unlock()

	writeJSON(w, 200, copyM)
}

// StopLocalModel POST /api/models/local/{id}/stop
func StopLocalModel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	llamaCmdMu.Lock()
	// Only stop the server when the requested model is the running one.
	if llamaCmd == nil || runningID != id {
		llamaCmdMu.Unlock()
		apiError(w, 400, "Model is not the running instance: "+id)
		return
	}
	if llamaCmd.Process != nil {
		_ = llamaCmd.Process.Kill()
	}
	llamaCmd = nil
	runningID = ""
	llamaCmdMu.Unlock()

	localModelsMu.Lock()
	if m, ok := localModels[id]; ok {
		m.Status = "ready"
		m.Endpoint = ""
	}
	localModelsMu.Unlock()

	writeJSON(w, 200, map[string]string{"stopped": id})
}

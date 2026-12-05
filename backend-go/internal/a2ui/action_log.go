package a2ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ActionLogEntry records any UI press, command, or script execution.
type ActionLogEntry struct {
	ID        string `json:"id"`
	Product   string `json:"product"` // "harness" | "assistant"
	Kind      string `json:"kind"`    // "button" | "command" | "script"
	Detail    string `json:"detail"`
	Timestamp string `json:"timestamp"`
}

var (
	logMu      sync.Mutex
	logEntries []ActionLogEntry
	logFile    = filepath.Join("data", "judge-actions.jsonl")
)

// RecordAction appends an action log entry to memory, disk (JSONL), and the event bus.
func RecordAction(id, product, kind, detail string) {
	entry := ActionLogEntry{
		ID:        id,
		Product:   product,
		Kind:      kind,
		Detail:    detail,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	logMu.Lock()
	logEntries = append(logEntries, entry)
	if len(logEntries) > 200 {
		logEntries = logEntries[len(logEntries)-200:]
	}
	_ = os.MkdirAll(filepath.Dir(logFile), 0o755)
	if f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		if b, err := json.Marshal(entry); err == nil {
			_, _ = f.Write(append(b, '\n'))
		}
		_ = f.Close()
	}
	logMu.Unlock()

	GlobalBus.Publish(product, "action.log", entry)
}

// ListActions returns recent action log entries.
func ListActions() []ActionLogEntry {
	logMu.Lock()
	defer logMu.Unlock()
	out := make([]ActionLogEntry, len(logEntries))
	copy(out, logEntries)
	return out
}

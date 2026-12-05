package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"judge/internal/a2ui"
	"judge/internal/assistant"
	"judge/internal/harness"
	"judge/internal/tunnel"
)

// GetTunnelStatus returns the current mobile tunnel status.
func GetTunnelStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, tunnel.GetStatus())
}

// PostHarnessMessage handles chat messages for the OpenCode Harness.
func PostHarnessMessage(w http.ResponseWriter, r *http.Request) {
	var req harness.MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, harness.SendMessage(req))
}

// PostAssistantMessage handles chat messages for the Nod by n8n AI Assistant.
func PostAssistantMessage(w http.ResponseWriter, r *http.Request) {
	var req assistant.MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, assistant.SendMessage(req))
}

// GetA2UIState returns current action logs and context todos.
func GetA2UIState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"actions": a2ui.ListActions(),
		"todos":   a2ui.ListTodos(),
	})
}

// ToggleA2UITodo toggles a todo item's done state.
func ToggleA2UITodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, ok := a2ui.ToggleTodo(id)
	if !ok {
		http.Error(w, "todo not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// TriggerDemoDownload simulates a download progress bar event for A2UI testing.
func TriggerDemoDownload(w http.ResponseWriter, r *http.Request) {
	product := r.URL.Query().Get("product")
	if product == "" {
		product = "harness"
	}
	id := fmt.Sprintf("dl-%d", time.Now().UnixNano())
	a2ui.StartDownload(id, product, "opencode-harness-v1.tar.gz", 6)
	a2ui.RecordAction(fmt.Sprintf("act-%d", time.Now().UnixNano()), product, "button", "Started download: opencode-harness-v1.tar.gz")

	go func() {
		for _, pct := range []float64{25, 55, 85} {
			time.Sleep(500 * time.Millisecond)
			eta := int((100 - pct) / 20)
			a2ui.UpdateDownload(id, pct, eta)
		}
		time.Sleep(500 * time.Millisecond)
		a2ui.CompleteDownload(id)
	}()

	writeJSON(w, http.StatusOK, map[string]string{"id": id, "status": "started"})
}

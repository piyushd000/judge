package api

import (
	"net/http"
	"strings"
	"time"

	"judge/internal/db"
	"judge/internal/execution"
	"judge/internal/keystore"
	"judge/internal/models"
)

// CreateSession POST /api/sessions
func CreateSession(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.Prompt) == "" {
		apiError(w, 400, "Prompt cannot be empty")
		return
	}
	if len(req.Models) == 0 {
		apiError(w, 400, "At least one model must be selected")
		return
	}
	if req.Mode == "" {
		req.Mode = models.ModeModel
	}

	sessionID := newUUID()
	title := req.Prompt
	if len(req.Prompt) > 40 {
		title = utf8Truncate(req.Prompt, 40) + "..."
	}
	if req.Title != nil && *req.Title != "" {
		title = *req.Title
	}

	runners := []*execution.Runner{}
	specs := []map[string]interface{}{}
	for _, target := range req.Models {
		execID := newUUID()
		apiKey := ""
		if k := keystore.Store.GetKey(target.ProviderID); k != nil {
			apiKey = *k
		}
		baseURL := ""
		if target.CustomEndpoint != nil && *target.CustomEndpoint != "" {
			baseURL = *target.CustomEndpoint
		} else if b := keystore.Store.GetBaseURL(target.ProviderID); b != nil {
			baseURL = *b
		}

		reqTemp := 0.0
		if target.Temperature != 0 {
			reqTemp = target.Temperature
		}
		reqMax := 0
		if target.MaxTokens != nil {
			reqMax = *target.MaxTokens
		}
		// Prefer explicit request values, then the saved provider settings,
		// then the 0.7 default — never silently ignore configured values.
		temperature, maxTokens := providerConfig(target.ProviderID, reqTemp, reqMax)

		runners = append(runners, execution.NewRunner(execution.RunnerSpec{
			SessionID:      sessionID,
			ExecutionID:    execID,
			ColumnIndex:    target.ColumnIndex,
			ProviderID:     target.ProviderID,
			ModelID:        target.ModelID,
			Prompt:         req.Prompt,
			Mode:           req.Mode,
			Temperature:    temperature,
			MaxTokens:      maxTokens,
			CustomEndpoint: baseURL,
			APIKey:         apiKey,
			EventCallback:  execution.Orch.Broadcast,
		}))

		specs = append(specs, map[string]interface{}{
			"id":           execID,
			"provider_id":  target.ProviderID,
			"model_id":     target.ModelID,
			"column_index": target.ColumnIndex,
			"status":       "pending",
		})
	}

	if err := db.DB.CreateSession(sessionID, title, req.Prompt, string(req.Mode), specs); err != nil {
		apiError(w, 500, "Failed to create session: "+err.Error())
		return
	}

	// Launch all runners concurrently in the background.
	execution.Orch.StartSession(sessionID, runners)

	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 500, "Failed to load session")
		return
	}
	writeJSON(w, 200, sess)
}

// GetSession GET /api/sessions/{session_id}
func GetSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 404, "Session not found")
		return
	}
	writeJSON(w, 200, sess)
}

// StreamSessionEvents GET /api/sessions/{session_id}/stream — SSE endpoint.
func StreamSessionEvents(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 404, "Session not found")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		apiError(w, 500, "Streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)

	ch, replay := execution.Orch.Subscribe(sessionID)
	defer execution.Orch.Unsubscribe(sessionID, ch)

	// Replay events emitted before this client subscribed. Without this, fast
	// executions can finish before the browser opens EventSource and their
	// columns would stay "pending" forever.
	for _, ev := range replay {
		line, err := ev.ToSSE()
		if err != nil {
			continue
		}
		if _, werr := w.Write([]byte(line)); werr != nil {
			return
		}
	}
	flusher.Flush()

	ctx := r.Context()
	heartbeat := time.NewTicker(1 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-ch:
			line, err := ev.ToSSE()
			if err == nil {
				if _, err := w.Write([]byte(line)); err != nil {
					return
				}
				flusher.Flush()
			}
		case <-heartbeat.C:
			// Keep-alive heartbeat comment.
			if _, err := w.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// CancelSession POST /api/sessions/{session_id}/cancel
func CancelSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	executionID := r.URL.Query().Get("execution_id")
	execution.Orch.Cancel(sessionID, executionID)
	writeJSON(w, 200, map[string]interface{}{
		"status": "cancelled", "session_id": sessionID, "execution_id": executionID,
	})
}

// RetrySession POST /api/sessions/{session_id}/retry
func RetrySession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	executionID := r.URL.Query().Get("execution_id")
	if err := execution.Orch.Retry(sessionID, executionID); err != nil {
		apiError(w, 409, err.Error())
		return
	}
	writeJSON(w, 200, map[string]interface{}{
		"status": "retrying", "session_id": sessionID, "execution_id": executionID,
	})
}

// Health GET /api/health
func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok", "app": "judge", "version": "1.0.0"})
}

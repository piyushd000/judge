package api

import (
	"net/http"
	"strconv"

	"judge/internal/db"
)

// ListHistory GET /api/history?limit=
func ListHistory(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	sessions, err := db.DB.ListSessions(limit)
	if err != nil {
		apiError(w, 500, "Failed to load history")
		return
	}
	writeJSON(w, 200, sessions)
}

// DeleteHistorySession DELETE /api/history/{session_id}
func DeleteHistorySession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 404, "Session not found")
		return
	}
	if err := db.DB.DeleteSession(sessionID); err != nil {
		apiError(w, 500, "Failed to delete session")
		return
	}
	writeJSON(w, 200, map[string]interface{}{"status": "deleted", "session_id": sessionID})
}

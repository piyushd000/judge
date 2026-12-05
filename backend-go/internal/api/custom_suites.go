package api

import (
	"encoding/json"
	"net/http"

	"judge/internal/db"
)

// CustomTask represents a single prompt + expected answer pair in a custom suite.
type CustomTask struct {
	Prompt   string `json:"prompt"`
	Expected string `json:"expected"`
}

// CustomSuite represents a user-defined benchmark suite stored in SQLite.
type CustomSuite struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Tasks     []CustomTask `json:"tasks"`
	CreatedAt string       `json:"created_at,omitempty"`
}

// ListCustomSuites GET /api/benchmark/suites
func ListCustomSuites(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id, name, tasks_json, created_at FROM custom_suites ORDER BY created_at DESC`)
	if err != nil {
		apiError(w, 500, "Failed to query custom suites")
		return
	}
	defer rows.Close()

	suites := []CustomSuite{}
	for rows.Next() {
		var s CustomSuite
		var tasksJSON string
		if err := rows.Scan(&s.ID, &s.Name, &tasksJSON, &s.CreatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(tasksJSON), &s.Tasks)
		suites = append(suites, s)
	}
	writeJSON(w, 200, suites)
}

// CreateCustomSuite POST /api/benchmark/suites
func CreateCustomSuite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string       `json:"name"`
		Tasks []CustomTask `json:"tasks"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Name == "" || len(req.Tasks) == 0 {
		apiError(w, 400, "Suite name and at least one task are required")
		return
	}

	id := newUUID()
	tasksBytes, _ := json.Marshal(req.Tasks)
	if _, err := db.DB.Exec(
		`INSERT INTO custom_suites (id, name, tasks_json) VALUES (?, ?, ?)`,
		id, req.Name, string(tasksBytes),
	); err != nil {
		apiError(w, 500, "Failed to save custom suite")
		return
	}

	writeJSON(w, 201, CustomSuite{
		ID:    id,
		Name:  req.Name,
		Tasks: req.Tasks,
	})
}

// DeleteCustomSuite DELETE /api/benchmark/suites/{id}
func DeleteCustomSuite(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := db.DB.Exec(`DELETE FROM custom_suites WHERE id = ?`, id); err != nil {
		apiError(w, 500, "Failed to delete custom suite")
		return
	}
	writeJSON(w, 200, map[string]string{"deleted": id})
}

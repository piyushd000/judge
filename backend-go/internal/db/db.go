// Package db provides local SQLite persistence for sessions, executions,
// events, evaluations and attachments.
package db

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"time"

	"judge/internal/config"
	"judge/internal/models"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

type Database struct {
	path string
	conn *sql.DB
}

var DB *Database

func Init() error {
	d := &Database{path: config.DBPath}
	// busy_timeout serializes writers; multiple connections avoid the
	// single-conn deadlock when nested queries iterate session rows.
	conn, err := sql.Open("sqlite", d.path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	conn.SetMaxOpenConns(8)
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		conn.Close()
		return err
	}
	if _, err := conn.Exec(string(schema)); err != nil {
		conn.Close()
		return err
	}
	d.conn = conn
	DB = d
	return nil
}

func (d *Database) Close() error {
	if d.conn != nil {
		return d.conn.Close()
	}
	return nil
}

// Query exposes sql.DB.Query for custom queries.
func (d *Database) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return d.conn.Query(query, args...)
}

// QueryRow exposes sql.DB.QueryRow for single-row lookups.
func (d *Database) QueryRow(query string, args ...interface{}) *sql.Row {
	return d.conn.QueryRow(query, args...)
}

// Exec exposes sql.DB.Exec for custom statements.
func (d *Database) Exec(query string, args ...interface{}) (sql.Result, error) {
	return d.conn.Exec(query, args...)
}

// parseTime tolerates both RFC3339 and SQLite CURRENT_TIMESTAMP formats.
func parseTime(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, *s); err == nil {
			return &t
		}
	}
	return nil
}

func parseTimePtr(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	return parseTime(&s.String)
}

func (d *Database) CreateSession(sessionID, title, prompt, mode string, specs []map[string]interface{}) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		"INSERT OR REPLACE INTO sessions (id, title, prompt, mode) VALUES (?, ?, ?, ?)",
		sessionID, title, prompt, mode); err != nil {
		return err
	}
	for _, ex := range specs {
		if _, err := tx.Exec(`
			INSERT INTO executions (
				id, session_id, provider_id, model_id, column_index,
				status, workspace_path
			) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			ex["id"], sessionID, ex["provider_id"], ex["model_id"],
			ex["column_index"], ex["status"], ex["workspace_path"]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *Database) UpdateExecutionStart(executionID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := d.conn.Exec(
		"UPDATE executions SET status = 'running', start_time = ? WHERE id = ?",
		now, executionID)
	return err
}

func (d *Database) UpdateExecutionResult(executionID, status, finalOutput string,
	inputTokens, outputTokens int, durationMs, estimatedCost float64,
	errorMessage, workspacePath *string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := d.conn.Exec(`
		UPDATE executions SET
			status = ?,
			final_output = ?,
			input_tokens = ?,
			output_tokens = ?,
			duration_ms = ?,
			estimated_cost = ?,
			error_message = ?,
			workspace_path = COALESCE(?, workspace_path),
			end_time = ?
		WHERE id = ?`,
		status, finalOutput, inputTokens, outputTokens, durationMs,
		estimatedCost, errorMessage, workspacePath, now, executionID)
	return err
}

func (d *Database) AppendEvent(executionID, eventType string, payload map[string]interface{}) error {
	pj, _ := json.Marshal(payload)
	_, err := d.conn.Exec(
		"INSERT INTO execution_events (execution_id, event_type, payload_json) VALUES (?, ?, ?)",
		executionID, eventType, string(pj))
	return err
}

func (d *Database) GetSession(sessionID string) (*models.Session, error) {
	var id, title, prompt, mode, createdAt sql.NullString
	row := d.conn.QueryRow("SELECT id, title, prompt, mode, created_at FROM sessions WHERE id = ?", sessionID)
	if err := row.Scan(&id, &title, &prompt, &mode, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	rows, err := d.conn.Query(`
		SELECT id, session_id, provider_id, model_id, column_index, status,
		       start_time, end_time, duration_ms, input_tokens, output_tokens,
		       estimated_cost, error_message, final_output, workspace_path
		FROM executions WHERE session_id = ? ORDER BY column_index ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	executions := []models.Execution{}
	for rows.Next() {
		var e models.Execution
		var startTime, endTime, errMsg, workspacePath sql.NullString
		var finalOutput sql.NullString
		if err := rows.Scan(&e.ID, &e.SessionID, &e.ProviderID, &e.ModelID, &e.ColumnIndex,
			&e.Status, &startTime, &endTime, &e.DurationMs, &e.InputTokens, &e.OutputTokens,
			&e.EstimatedCost, &errMsg, &finalOutput, &workspacePath); err != nil {
			return nil, err
		}
		e.StartTime = parseTimePtr(startTime)
		e.EndTime = parseTimePtr(endTime)
		e.ErrorMessage = func() *string { if !errMsg.Valid || errMsg.String == "" { return nil }; v := errMsg.String; return &v }()
		e.FinalOutput = finalOutput.String
		e.WorkspacePath = func() *string { if !workspacePath.Valid || workspacePath.String == "" { return nil }; v := workspacePath.String; return &v }()
		executions = append(executions, e)
	}

	createdAtT := parseTime(&createdAt.String)
	if createdAtT == nil {
		now := time.Now().UTC()
		createdAtT = &now
	}
	return &models.Session{
		ID: id.String, Title: title.String, Prompt: prompt.String,
		Mode: models.ExecutionMode(mode.String), CreatedAt: *createdAtT,
		Executions: executions,
	}, nil
}

func (d *Database) ListSessions(limit int) ([]*models.Session, error) {
	rows, err := d.conn.Query("SELECT id FROM sessions ORDER BY created_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sessions := []*models.Session{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		s, err := d.GetSession(id)
		if err != nil {
			return nil, err
		}
		if s != nil {
			sessions = append(sessions, s)
		}
	}
	return sessions, nil
}

func (d *Database) DeleteSession(sessionID string) error {
	_, err := d.conn.Exec("DELETE FROM sessions WHERE id = ?", sessionID)
	return err
}

func (d *Database) AddEvaluation(eval *models.Evaluation) error {
	_, err := d.conn.Exec(`
		INSERT INTO evaluations (id, session_id, execution_id, evaluator_type, metric_name, score, feedback, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		eval.ID, eval.SessionID, eval.ExecutionID, eval.EvaluatorType, eval.MetricName,
		eval.Score, eval.Feedback, eval.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (d *Database) GetEvaluations(sessionID string) ([]models.Evaluation, error) {
	rows, err := d.conn.Query(`
		SELECT id, session_id, execution_id, evaluator_type, metric_name, score, feedback, created_at
		FROM evaluations WHERE session_id = ? ORDER BY created_at ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Evaluation{}
	for rows.Next() {
		var e models.Evaluation
		var executionID, feedback sql.NullString
		var createdAt sql.NullString
		var score sql.NullFloat64
		if err := rows.Scan(&e.ID, &e.SessionID, &executionID, &e.EvaluatorType,
			&e.MetricName, &score, &feedback, &createdAt); err != nil {
			return nil, err
		}
		e.ExecutionID = func() *string { if !executionID.Valid || executionID.String == "" { return nil }; v := executionID.String; return &v }()
		if score.Valid {
			v := score.Float64
			e.Score = &v
		}
		e.Feedback = func() *string { if !feedback.Valid || feedback.String == "" { return nil }; v := feedback.String; return &v }()
		if t := parseTime(&createdAt.String); t != nil {
			e.CreatedAt = *t
		} else {
			e.CreatedAt = time.Now().UTC()
		}
		out = append(out, e)
	}
	return out, nil
}

func (d *Database) InsertAttachment(id, sessionID, filename, filePath string, fileSize int64, mimeType string) error {
	_, err := d.conn.Exec(`
		INSERT INTO attachments (id, session_id, filename, file_path, file_size, mime_type)
		VALUES (?, ?, ?, ?, ?, ?)`,
		id, sessionID, filename, filePath, fileSize, mimeType)
	return err
}

func (d *Database) GetAttachment(id string) (filename, filePath, mimeType string, err error) {
	row := d.conn.QueryRow("SELECT filename, file_path, mime_type FROM attachments WHERE id = ?", id)
	err = row.Scan(&filename, &filePath, &mimeType)
	if err == sql.ErrNoRows {
		return "", "", "", fmt.Errorf("not found")
	}
	return
}

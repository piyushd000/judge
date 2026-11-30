// Package models defines the API schemas shared with the React frontend.
// Field names use snake_case to match the original FastAPI contract exactly.
package models

import "time"

type ExecutionMode string

const (
	ModeModel ExecutionMode = "model"
	ModeAgent ExecutionMode = "agent"
)

type ExecutionStatus string

const (
	StatusPending   ExecutionStatus = "pending"
	StatusRunning   ExecutionStatus = "running"
	StatusCompleted ExecutionStatus = "completed"
	StatusFailed    ExecutionStatus = "failed"
	StatusCancelled ExecutionStatus = "cancelled"
)

type ModelTarget struct {
	ProviderID     string   `json:"provider_id"`
	ModelID        string   `json:"model_id"`
	DisplayName    *string  `json:"display_name"`
	ColumnIndex    int      `json:"column_index"`
	Temperature    float64  `json:"temperature"`
	MaxTokens      *int     `json:"max_tokens"`
	CustomEndpoint *string  `json:"custom_endpoint"`
}

type CreateSessionRequest struct {
	Prompt        string        `json:"prompt"`
	Mode          ExecutionMode `json:"mode"`
	Models        []ModelTarget `json:"models"`
	Title         *string       `json:"title"`
	AttachmentIDs []string      `json:"attachment_ids"`
}

type Execution struct {
	ID            string          `json:"id"`
	SessionID     string          `json:"session_id"`
	ProviderID    string          `json:"provider_id"`
	ModelID       string          `json:"model_id"`
	ColumnIndex   int             `json:"column_index"`
	Status        ExecutionStatus `json:"status"`
	StartTime     *time.Time      `json:"start_time"`
	EndTime       *time.Time      `json:"end_time"`
	DurationMs    float64         `json:"duration_ms"`
	InputTokens   int             `json:"input_tokens"`
	OutputTokens  int             `json:"output_tokens"`
	EstimatedCost float64         `json:"estimated_cost"`
	ErrorMessage  *string         `json:"error_message"`
	FinalOutput   string          `json:"final_output"`
	WorkspacePath *string         `json:"workspace_path"`
}

type Session struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	Prompt     string        `json:"prompt"`
	Mode       ExecutionMode `json:"mode"`
	CreatedAt  time.Time     `json:"created_at"`
	Executions []Execution   `json:"executions"`
}

type Evaluation struct {
	ID            string     `json:"id"`
	SessionID     string     `json:"session_id"`
	ExecutionID   *string    `json:"execution_id"`
	EvaluatorType string     `json:"evaluator_type"`
	MetricName    string     `json:"metric_name"`
	Score         *float64   `json:"score"`
	Feedback      *string    `json:"feedback"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ProviderKeyIn struct {
	ProviderID     string   `json:"provider_id"`
	APIKey         string   `json:"api_key"`
	BaseURL        *string  `json:"base_url"`
	Temperature    *float64 `json:"temperature"`
	MaxTokens      *int     `json:"max_tokens"`
	OrganizationID *string  `json:"organization_id"`
}

type ProviderStatus struct {
	ProviderID      string   `json:"provider_id"`
	DisplayName     string   `json:"display_name"`
	HasKey          bool     `json:"has_key"`
	BaseURL         *string  `json:"base_url"`
	Temperature     *float64 `json:"temperature"`
	MaxTokens       *int     `json:"max_tokens"`
	OrganizationID  *string  `json:"organization_id"`
	AvailableModels []string `json:"available_models"`
}

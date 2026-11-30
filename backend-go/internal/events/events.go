// Package events defines the execution event model streamed to the frontend
// over Server-Sent Events.
package events

import (
	"encoding/json"
	"fmt"
	"time"
)

type EventType string

const (
	ExecutionStarted    EventType = "execution_started"
	TextStreamed        EventType = "text_streamed"
	StatusChanged       EventType = "status_changed"
	MetricsUpdated      EventType = "metrics_updated"
	ToolStarted         EventType = "tool_started"
	ToolCompleted       EventType = "tool_completed"
	FileCreated         EventType = "file_created"
	FileUpdated         EventType = "file_updated"
	ErrorOccurred       EventType = "error_occurred"
	ExecutionCompleted  EventType = "execution_completed"
	ExecutionCancelled  EventType = "execution_cancelled"
)

// ExecutionEvent mirrors the Python ExecutionEvent pydantic model.
type ExecutionEvent struct {
	SessionID    string                 `json:"session_id"`
	ExecutionID  string                 `json:"execution_id"`
	ColumnIndex  int                    `json:"column_index"`
	EventType    EventType              `json:"event_type"`
	Timestamp    float64                `json:"timestamp"`
	Payload      map[string]interface{} `json:"payload"`
}

// New builds an event with the current unix timestamp.
func New(sessionID, executionID string, column int, et EventType, payload map[string]interface{}) ExecutionEvent {
	return ExecutionEvent{
		SessionID:   sessionID,
		ExecutionID: executionID,
		ColumnIndex: column,
		EventType:   et,
		Timestamp:   float64(time.Now().UnixNano()) / 1e9,
		Payload:     payload,
	}
}

// ToSSE formats the event as a standard Server-Sent Event block.
func (e ExecutionEvent) ToSSE() (string, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("event: %s\ndata: %s\n\n", e.EventType, data), nil
}

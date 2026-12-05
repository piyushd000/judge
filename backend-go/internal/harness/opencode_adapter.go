package harness

import (
	"fmt"
	"time"

	"judge/internal/a2ui"
)

// MessageRequest represents a prompt sent to the OpenCode harness.
type MessageRequest struct {
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt"`
}

// MessageResponse represents the harness reply.
type MessageResponse struct {
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
	Source    string `json:"source"`
}

// SendMessage routes a prompt to the OpenCode harness (stubbed until vendor/opencode is plugged in).
func SendMessage(req MessageRequest) MessageResponse {
	id := fmt.Sprintf("act-%d", time.Now().UnixNano())
	a2ui.RecordAction(id, "harness", "command", "opencode.run: "+req.Prompt)
	a2ui.AddTodo(fmt.Sprintf("todo-%d", time.Now().UnixNano()), "harness", "Review OpenCode output", req.Prompt)

	return MessageResponse{
		SessionID: req.SessionID,
		Reply:     fmt.Sprintf("[OpenCode Harness Stub] Received: %q. Plug in vendor/opencode to execute live.", req.Prompt),
		Source:    "opencode-stub",
	}
}

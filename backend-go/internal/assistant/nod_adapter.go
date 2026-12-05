package assistant

import (
	"fmt"
	"time"

	"judge/internal/a2ui"
)

// MessageRequest represents a prompt sent to the Nod by n8n AI Assistant.
type MessageRequest struct {
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt"`
}

// MessageResponse represents the AI Assistant reply.
type MessageResponse struct {
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
	Source    string `json:"source"`
}

// SendMessage routes a prompt to Nod by n8n (stubbed until Nod webhook/process is plugged in).
func SendMessage(req MessageRequest) MessageResponse {
	id := fmt.Sprintf("act-%d", time.Now().UnixNano())
	a2ui.RecordAction(id, "assistant", "script", "nod.trigger: "+req.Prompt)
	a2ui.AddTodo(fmt.Sprintf("todo-%d", time.Now().UnixNano()), "assistant", "Follow up on assistant task", req.Prompt)

	return MessageResponse{
		SessionID: req.SessionID,
		Reply:     fmt.Sprintf("[AI Assistant / Nod by n8n Stub] Received: %q. Connect Nod webhook to execute live.", req.Prompt),
		Source:    "nod-stub",
	}
}

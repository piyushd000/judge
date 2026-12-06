package execution

import (
	"context"
	"sync"
	"time"

	"judge/internal/agents"
	"judge/internal/db"
	"judge/internal/events"
	"judge/internal/models"
	"judge/internal/providers"
)

// RunnerSpec describes one execution column.
type RunnerSpec struct {
	SessionID      string
	ExecutionID    string
	ColumnIndex    int
	ProviderID     string
	ModelID        string
	Prompt         string
	Mode           models.ExecutionMode
	Temperature    float64
	MaxTokens      int
	CustomEndpoint string
	APIKey         string
	EventCallback  EventCallback
}

// Runner manages the independent execution lifecycle of a single model column.
type Runner struct {
	spec RunnerSpec

	statusMu sync.RWMutex
	ctx      context.Context
	cancel   func()

	status       models.ExecutionStatus
	accumulated  string
	inputTokens  int
	outputTokens int
	durationMs   float64
	estimatedCost float64
	errorMessage *string
	workspacePath *string
}

func NewRunner(spec RunnerSpec) *Runner {
	ctx, cancel := newRunContext()
	return &Runner{spec: spec, ctx: ctx, cancel: cancel, status: models.StatusPending}
}

// Status returns the current execution status (safe for concurrent reads).
func (r *Runner) Status() string {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return string(r.status)
}

func (r *Runner) setStatus(s models.ExecutionStatus) {
	r.statusMu.Lock()
	r.status = s
	r.statusMu.Unlock()
}

func (r *Runner) getStatus() models.ExecutionStatus {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return r.status
}

// ExecutionID returns the execution's unique id.
func (r *Runner) ExecutionID() string { return r.spec.ExecutionID }

func (r *Runner) Cancel() { r.cancel() }

func (r *Runner) emit(et events.EventType, payload map[string]interface{}) {
	ev := events.New(r.spec.SessionID, r.spec.ExecutionID, r.spec.ColumnIndex, et, payload)
	if r.spec.EventCallback != nil {
		r.spec.EventCallback(ev)
	}
	_ = db.DB.AppendEvent(r.spec.ExecutionID, string(et), payload)
}

// Run executes the full lifecycle: stream from provider (or agent), then finalize in DB.
func (r *Runner) Run() {
	r.setStatus(models.StatusRunning)
	_ = db.DB.UpdateExecutionStart(r.spec.ExecutionID)
	start := time.Now()

	r.emit(events.ExecutionStarted, map[string]interface{}{
		"model_id":     r.spec.ModelID,
		"provider_id":  r.spec.ProviderID,
		"column_index": r.spec.ColumnIndex,
	})

	adapter := providers.Get(r.spec.ProviderID)
	if adapter == nil {
		r.setStatus(models.StatusFailed)
		msg := "Unsupported provider: " + r.spec.ProviderID
		r.errorMessage = &msg
		r.emit(events.ErrorOccurred, map[string]interface{}{"error": msg})
		r.finalize(start, adapter)
		return
	}

	// Route by execution mode
	if r.spec.Mode == models.ModeAgent {
		agent := agents.NewAgentRunner(agents.AgentSpec{
			SessionID:      r.spec.SessionID,
			ModelID:        r.spec.ModelID,
			ProviderID:     r.spec.ProviderID,
			Prompt:         r.spec.Prompt,
			APIKey:         r.spec.APIKey,
			CustomEndpoint: r.spec.CustomEndpoint,
		}, func(et events.EventType, payload map[string]interface{}) {
			r.emit(et, payload)
		})
		ws := agent.WorkspacePath()
		r.workspacePath = &ws

		out, runErr := agent.Run(r.ctx)
		if runErr != nil {
			r.accumulated = out
			if r.ctx.Err() != nil {
				r.setStatus(models.StatusCancelled)
				r.emit(events.ExecutionCancelled, map[string]interface{}{"reason": "User stopped execution"})
			} else {
				r.setStatus(models.StatusFailed)
				msg := runErr.Error()
				r.errorMessage = &msg
				r.emit(events.ErrorOccurred, map[string]interface{}{"error": msg})
			}
		} else {
			r.accumulated = out
			if r.ctx.Err() != nil {
				r.setStatus(models.StatusCancelled)
				r.emit(events.ExecutionCancelled, map[string]interface{}{"reason": "User stopped execution"})
			} else {
				r.setStatus(models.StatusCompleted)
				r.emit(events.ExecutionCompleted, map[string]interface{}{
					"output":    r.accumulated,
					"workspace": r.workspacePath,
				})
			}
		}
		r.finalize(start, adapter)
		return
	}

	params := providers.ChatParams{
		ModelID:     r.spec.ModelID,
		Messages:    []providers.Message{{Role: "user", Content: r.spec.Prompt}},
		APIKey:      r.spec.APIKey,
		BaseURL:     r.spec.CustomEndpoint,
		Temperature: r.spec.Temperature,
		MaxTokens:   r.spec.MaxTokens,
	}

	err := adapter.StreamChat(r.ctx, params, func(chunk providers.StreamChunk) error {
		if r.ctx.Err() != nil {
			r.setStatus(models.StatusCancelled)
			r.emit(events.ExecutionCancelled, map[string]interface{}{"reason": "User stopped execution"})
			return providers.ErrStop
		}
		if chunk.Error != "" {
			r.setStatus(models.StatusFailed)
			msg := chunk.Error
			r.errorMessage = &msg
			r.emit(events.ErrorOccurred, map[string]interface{}{"error": msg})
			return providers.ErrStop
		}
		if chunk.DeltaText != "" {
			r.accumulated += chunk.DeltaText
			r.emit(events.TextStreamed, map[string]interface{}{"delta": chunk.DeltaText})
		}
		if chunk.InputTokens != nil && *chunk.InputTokens > r.inputTokens {
			r.inputTokens = *chunk.InputTokens
		}
		if chunk.OutputTokens != nil && *chunk.OutputTokens > r.outputTokens {
			r.outputTokens = *chunk.OutputTokens
		}

		curDuration := time.Since(start).Seconds() * 1000.0
		estCost := adapter.EstimateCost(r.spec.ModelID, r.inputTokens, r.outputTokens)
		r.emit(events.MetricsUpdated, map[string]interface{}{
			"duration_ms":    round(curDuration, 2),
			"input_tokens":   r.inputTokens,
			"output_tokens":  r.outputTokens,
			"estimated_cost": estCost,
		})
		return nil
	})

	// Cancellation may surface as a nil error from adapters (they normalise
	// context.Canceled), so check the context itself first and emit the
	// terminal event the UI needs to clear the column.
	if r.ctx.Err() != nil && r.getStatus() == models.StatusRunning {
		r.setStatus(models.StatusCancelled)
		r.emit(events.ExecutionCancelled, map[string]interface{}{"reason": "User stopped execution"})
	}

	if err != nil && r.getStatus() == models.StatusRunning {
		r.setStatus(models.StatusFailed)
		msg := err.Error()
		r.errorMessage = &msg
		r.emit(events.ErrorOccurred, map[string]interface{}{"error": msg})
	}

	if r.getStatus() == models.StatusRunning {
		r.setStatus(models.StatusCompleted)
		r.emit(events.ExecutionCompleted, map[string]interface{}{
			"output":        r.accumulated,
			"input_tokens":  r.inputTokens,
			"output_tokens": r.outputTokens,
		})
	}

	r.finalize(start, adapter)
}

func (r *Runner) finalize(start time.Time, adapter providers.Adapter) {
	r.durationMs = time.Since(start).Seconds() * 1000.0
	if adapter != nil {
		if r.inputTokens == 0 {
			r.inputTokens = len(r.spec.Prompt) / 4
			if r.inputTokens < 1 {
				r.inputTokens = 1
			}
		}
		if r.outputTokens == 0 {
			r.outputTokens = len(r.accumulated) / 4
			if r.outputTokens < 1 {
				r.outputTokens = 1
			}
		}
		r.estimatedCost = adapter.EstimateCost(r.spec.ModelID, r.inputTokens, r.outputTokens)
	}
	_ = db.DB.UpdateExecutionResult(
		r.spec.ExecutionID,
		string(r.getStatus()),
		r.accumulated,
		r.inputTokens,
		r.outputTokens,
		round(r.durationMs, 2),
		r.estimatedCost,
		r.errorMessage,
		r.workspacePath,
	)
}

func round(v float64, digits int) float64 {
	pow := 1.0
	for i := 0; i < digits; i++ {
		pow *= 10
	}
	return float64(int64(v*pow+0.5)) / pow
}

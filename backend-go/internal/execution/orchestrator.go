// Package execution manages the lifecycle of parallel model executions and
// the SSE event pipelines that stream them to the frontend.
package execution

import (
	"context"
	"sync"
	"time"

	"judge/internal/db"
	"judge/internal/events"
)

// EventCallback receives events for SSE fan-out and DB logging.
type EventCallback func(ev events.ExecutionEvent)

// Orchestrator coordinates parallel executions per session.
type Orchestrator struct {
	mu        sync.Mutex
	active    map[string]map[string]*Runner   // sessionID -> executionID -> runner
	subs      map[string][]chan events.ExecutionEvent
}

var Orch *Orchestrator

func init() {
	Orch = &Orchestrator{
		active: map[string]map[string]*Runner{},
		subs:   map[string][]chan events.ExecutionEvent{},
	}
}

// Subscribe registers a new event channel for a session.
func (o *Orchestrator) Subscribe(sessionID string) chan events.ExecutionEvent {
	o.mu.Lock()
	defer o.mu.Unlock()
	ch := make(chan events.ExecutionEvent, 256)
	o.subs[sessionID] = append(o.subs[sessionID], ch)
	return ch
}

func (o *Orchestrator) Unsubscribe(sessionID string, ch chan events.ExecutionEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	list := o.subs[sessionID]
	for i, c := range list {
		if c == ch {
			o.subs[sessionID] = append(list[:i], list[i+1:]...)
			break
		}
	}
	if len(o.subs[sessionID]) == 0 {
		delete(o.subs, sessionID)
	}
}

// Broadcast fans an event out to all subscribers of the session (non-blocking).
func (o *Orchestrator) Broadcast(ev events.ExecutionEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, ch := range o.subs[ev.SessionID] {
		select {
		case ch <- ev:
		default: // slow subscriber: drop to avoid blocking all columns
		}
	}
}

// StartSession creates runners for the given specs and launches them.
func (o *Orchestrator) StartSession(sessionID string, runners []*Runner) {
	o.mu.Lock()
	o.active[sessionID] = map[string]*Runner{}
	for _, r := range runners {
		o.active[sessionID][r.ExecutionID()] = r
	}
	o.mu.Unlock()

	for _, r := range runners {
		go o.runAndCleanup(sessionID, r)
	}
}

func (o *Orchestrator) runAndCleanup(sessionID string, r *Runner) {
	r.Run()
}

// Cancel cancels one or all executions in a session.
func (o *Orchestrator) Cancel(sessionID, executionID string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	runners, ok := o.active[sessionID]
	if !ok {
		return
	}
	if executionID != "" {
		if r, ok := runners[executionID]; ok {
			r.Cancel()
		}
		return
	}
	for _, r := range runners {
		r.Cancel()
	}
}

// Retry relaunches a single execution for a stored session.
func (o *Orchestrator) Retry(sessionID, executionID string) {
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		return
	}
	var exec *struct {
		ID          string
		ProviderID  string
		ModelID     string
		ColumnIndex int
	}
	for _, e := range sess.Executions {
		if e.ID == executionID {
			exec = &struct {
				ID          string
				ProviderID  string
				ModelID     string
				ColumnIndex int
			}{e.ID, e.ProviderID, e.ModelID, e.ColumnIndex}
			break
		}
	}
	if exec == nil {
		return
	}

	r := NewRunner(RunnerSpec{
		SessionID:      sessionID,
		ExecutionID:    executionID,
		ColumnIndex:    exec.ColumnIndex,
		ProviderID:     exec.ProviderID,
		ModelID:        exec.ModelID,
		Prompt:         sess.Prompt,
		Mode:           sess.Mode,
		Temperature:    0.7,
		CustomEndpoint: "",
		EventCallback:  o.Broadcast,
	})

	o.mu.Lock()
	if o.active[sessionID] == nil {
		o.active[sessionID] = map[string]*Runner{}
	}
	o.active[sessionID][executionID] = r
	o.mu.Unlock()

	go o.runAndCleanup(sessionID, r)
}

// WaitForSession blocks until all executions of the session reach a terminal
// state, with a timeout safety margin. Used by the benchmark flows only.
func (o *Orchestrator) WaitForSession(sessionID string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		o.mu.Lock()
		runners := o.active[sessionID]
		done := len(runners) == 0
		if !done {
			done = true
			for _, r := range runners {
				if r.Status() == "running" || r.Status() == "pending" {
					done = false
					break
				}
			}
		}
		o.mu.Unlock()
		if done {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Context helper for per-runner cancellation.
func newRunContext() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

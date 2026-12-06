// Package execution manages the lifecycle of parallel model executions and
// the SSE event pipelines that stream them to the frontend.
package execution

import (
	"context"
	"fmt"
	"sync"
	"time"

	"judge/internal/db"
	"judge/internal/events"
	"judge/internal/keystore"
	"judge/internal/models"
)

// EventCallback receives events for SSE fan-out and DB logging.
type EventCallback func(ev events.ExecutionEvent)

// maxHistoryPerSession bounds the per-session replay ring buffer.
const maxHistoryPerSession = 4096

// Orchestrator coordinates parallel executions per session.
type Orchestrator struct {
	mu      sync.Mutex
	active  map[string]map[string]*Runner // sessionID -> executionID -> runner
	subs    map[string][]chan events.ExecutionEvent
	history map[string][]events.ExecutionEvent // sessionID -> replay buffer
}

var Orch *Orchestrator

func init() {
	Orch = &Orchestrator{
		active:  map[string]map[string]*Runner{},
		subs:    map[string][]chan events.ExecutionEvent{},
		history: map[string][]events.ExecutionEvent{},
	}
}

// Subscribe registers a new event channel for a session and returns the events
// already emitted for it (snapshot + channel are taken atomically under one
// lock, so no event can fall between the two).
func (o *Orchestrator) Subscribe(sessionID string) (chan events.ExecutionEvent, []events.ExecutionEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	ch := make(chan events.ExecutionEvent, 256)
	o.subs[sessionID] = append(o.subs[sessionID], ch)
	snapshot := make([]events.ExecutionEvent, len(o.history[sessionID]))
	copy(snapshot, o.history[sessionID])
	return ch, snapshot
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

// Broadcast fans an event out to all subscribers of the session
// (non-blocking) and appends it to the replay buffer.
func (o *Orchestrator) Broadcast(ev events.ExecutionEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	buf := o.history[ev.SessionID]
	if len(buf) >= maxHistoryPerSession {
		buf = buf[len(buf)-maxHistoryPerSession+1:]
	}
	o.history[ev.SessionID] = append(buf, ev)
	for _, ch := range o.subs[ev.SessionID] {
		select {
		case ch <- ev:
		default:
			// Slow subscriber: never drop terminal events. Evict the oldest
			// queued event to make room so the UI can always clear its column.
			if isTerminalEvent(ev.EventType) {
				select {
				case <-ch:
				default:
				}
				select {
				case ch <- ev:
				default:
				}
			}
		}
	}
}

func isTerminalEvent(et events.EventType) bool {
	switch et {
	case events.ExecutionCompleted, events.ExecutionCancelled, events.ErrorOccurred:
		return true
	}
	return false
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
	o.mu.Lock()
	defer o.mu.Unlock()
	runners := o.active[sessionID]
	if runners == nil {
		return
	}
	delete(runners, r.ExecutionID())
	// Drop the session once every runner is terminal so finished sessions do
	// not accumulate in memory (replay history stays bounded separately).
	if len(runners) == 0 {
		delete(o.active, sessionID)
	}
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

// Retry relaunches a single execution for a stored session, restoring the
// saved provider credentials and generation settings. It refuses to start a
// second runner for an execution that is already active.
func (o *Orchestrator) Retry(sessionID, executionID string) error {
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		return fmt.Errorf("session not found")
	}
	o.mu.Lock()
	if runners := o.active[sessionID]; runners != nil {
		if _, busy := runners[executionID]; busy {
			o.mu.Unlock()
			return fmt.Errorf("execution is already running")
		}
	}
	o.mu.Unlock()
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
		return fmt.Errorf("execution not found")
	}

	apiKey := ""
	if k := keystore.Store.GetKey(exec.ProviderID); k != nil {
		apiKey = *k
	}
	baseURL := ""
	if b := keystore.Store.GetBaseURL(exec.ProviderID); b != nil {
		baseURL = *b
	}
	temperature, maxTokens := keystore.Store.ResolvedSettings(exec.ProviderID)

	r := NewRunner(RunnerSpec{
		SessionID:      sessionID,
		ExecutionID:    executionID,
		ColumnIndex:    exec.ColumnIndex,
		ProviderID:     exec.ProviderID,
		ModelID:        exec.ModelID,
		Prompt:         sess.Prompt,
		Mode:           models.ExecutionMode(sess.Mode),
		Temperature:    temperature,
		MaxTokens:      maxTokens,
		CustomEndpoint: baseURL,
		APIKey:         apiKey,
		EventCallback:  o.Broadcast,
	})

	o.mu.Lock()
	if o.active[sessionID] == nil {
		o.active[sessionID] = map[string]*Runner{}
	}
	// Re-check under the same lock that also publishes the runner: closes the
	// check-then-act window that could start two runners for one execution.
	if _, busy := o.active[sessionID][executionID]; busy {
		o.mu.Unlock()
		return fmt.Errorf("execution is already running")
	}
	o.active[sessionID][executionID] = r
	o.mu.Unlock()

	go o.runAndCleanup(sessionID, r)
	return nil
}

// ForgetSession drops the replay buffer for a deleted session.
func (o *Orchestrator) ForgetSession(sessionID string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.history, sessionID)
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

// Context helper for per-runner cancellation. (Kept for compatibility with
// Runner's construction; cancellation is driven by Runner.Cancel.)
func newRunContext() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

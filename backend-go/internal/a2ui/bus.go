package a2ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Event represents a real-time A2UI or product event sent over SSE.
type Event struct {
	Type      string      `json:"type"`
	Product   string      `json:"product"` // "harness" | "assistant" | "benchmarker"
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

// Bus is a thread-safe pub/sub hub for SSE clients.
type Bus struct {
	mu      sync.RWMutex
	clients map[chan Event]struct{}
}

// GlobalBus is the shared event bus for A2UI and product events.
var GlobalBus = &Bus{
	clients: make(map[chan Event]struct{}),
}

// Publish broadcasts an event to all connected SSE clients.
func (b *Bus) Publish(product, eventType string, payload interface{}) {
	evt := Event{
		Type:      eventType,
		Product:   product,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   payload,
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.clients {
		select {
		case ch <- evt:
		default:
			// Drop if client buffer is full to avoid blocking producers.
		}
	}
}

// Subscribe registers a new client channel.
func (b *Bus) Subscribe() chan Event {
	ch := make(chan Event, 64)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

// Unsubscribe removes a client channel.
func (b *Bus) Unsubscribe(ch chan Event) {
	b.mu.Lock()
	delete(b.clients, ch)
	close(ch)
	b.mu.Unlock()
}

// StreamEvents handles GET /api/a2ui/stream using Server-Sent Events (SSE).
func StreamEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	ch := GlobalBus.Subscribe()
	defer GlobalBus.Unsubscribe(ch)

	// Send initial connected ping
	fmt.Fprintf(w, "event: connected\ndata: {\"status\":\"ok\"}\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case evt := <-ch:
			data, err := json.Marshal(evt)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

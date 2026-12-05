package a2ui

import (
	"sync"
	"time"
)

// TodoItem represents a context-derived task in the A2UI To-Do list.
type TodoItem struct {
	ID        string `json:"id"`
	Product   string `json:"product"`
	Title     string `json:"title"`
	Context   string `json:"context,omitempty"`
	Done      bool   `json:"done"`
	UpdatedAt string `json:"updated_at"`
}

var (
	todoMu sync.RWMutex
	todos  = make([]TodoItem, 0)
)

// AddTodo adds a new context-linked todo item and broadcasts todo.update.
func AddTodo(id, product, title, context string) TodoItem {
	item := TodoItem{
		ID:        id,
		Product:   product,
		Title:     title,
		Context:   context,
		Done:      false,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	todoMu.Lock()
	todos = append(todos, item)
	todoMu.Unlock()

	GlobalBus.Publish(product, "todo.update", item)
	return item
}

// ToggleTodo flips the Done state of a todo item.
func ToggleTodo(id string) (TodoItem, bool) {
	todoMu.Lock()
	defer todoMu.Unlock()
	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = !todos[i].Done
			todos[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			item := todos[i]
			GlobalBus.Publish(item.Product, "todo.update", item)
			return item, true
		}
	}
	return TodoItem{}, false
}

// ListTodos returns all current todo items.
func ListTodos() []TodoItem {
	todoMu.RLock()
	defer todoMu.RUnlock()
	out := make([]TodoItem, len(todos))
	copy(out, todos)
	return out
}

package a2ui

import (
	"sync"
	"time"
)

// DownloadItem tracks an active or completed download for the A2UI DownloadBar.
type DownloadItem struct {
	ID         string  `json:"id"`
	Product    string  `json:"product"` // "harness" | "assistant"
	Name       string  `json:"name"`
	Percent    float64 `json:"percent"`
	ETASeconds int     `json:"eta_seconds"`
	Status     string  `json:"status"` // "downloading" | "completed" | "error"
	UpdatedAt  string  `json:"updated_at"`
}

var (
	downloadsMu sync.RWMutex
	downloads   = make(map[string]*DownloadItem)
)

// StartDownload registers a new download and emits a download.start event.
func StartDownload(id, product, name string, etaSeconds int) {
	downloadsMu.Lock()
	item := &DownloadItem{
		ID:         id,
		Product:    product,
		Name:       name,
		Percent:    0,
		ETASeconds: etaSeconds,
		Status:     "downloading",
		UpdatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	downloads[id] = item
	downloadsMu.Unlock()

	GlobalBus.Publish(product, "download.start", item)
}

// UpdateDownload updates percentage and ETA and emits download.progress.
func UpdateDownload(id string, percent float64, etaSeconds int) {
	downloadsMu.Lock()
	item, ok := downloads[id]
	if !ok {
		downloadsMu.Unlock()
		return
	}
	item.Percent = percent
	item.ETASeconds = etaSeconds
	item.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	copyItem := *item
	downloadsMu.Unlock()

	GlobalBus.Publish(copyItem.Product, "download.progress", copyItem)
}

// CompleteDownload marks a download as completed and emits download.complete.
func CompleteDownload(id string) {
	downloadsMu.Lock()
	item, ok := downloads[id]
	if !ok {
		downloadsMu.Unlock()
		return
	}
	item.Percent = 100
	item.ETASeconds = 0
	item.Status = "completed"
	item.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	copyItem := *item
	downloadsMu.Unlock()

	GlobalBus.Publish(copyItem.Product, "download.complete", copyItem)
}

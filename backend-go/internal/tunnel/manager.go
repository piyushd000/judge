package tunnel

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
)

// Status represents the mobile tunnel state.
type Status struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"` // e.g. "cloudflared" | "ngrok" | "local"
	PublicURL string `json:"public_url,omitempty"`
	Token     string `json:"token,omitempty"`
}

var (
	mu     sync.RWMutex
	status = Status{
		Enabled:  false,
		Provider: "local",
		Token:    generateToken(),
	}
)

func generateToken() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// GetStatus returns the current tunnel status.
func GetStatus() Status {
	mu.RLock()
	defer mu.RUnlock()
	return status
}

// SetStatus updates the tunnel status (e.g., when a tunnel process starts/stops).
func SetStatus(enabled bool, provider, publicURL string) Status {
	mu.Lock()
	defer mu.Unlock()
	status.Enabled = enabled
	if provider != "" {
		status.Provider = provider
	}
	status.PublicURL = publicURL
	return status
}

// AuthMiddleware enforces bearer/PIN token for non-localhost requests (e.g. via mobile tunnel).
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.RemoteAddr
		if strings.HasPrefix(host, "127.0.0.1:") || strings.HasPrefix(host, "[::1]:") || strings.HasPrefix(host, "localhost:") {
			next.ServeHTTP(w, r)
			return
		}

		mu.RLock()
		expected := status.Token
		mu.RUnlock()

		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if auth == "" {
			auth = r.URL.Query().Get("token")
		}
		if expected != "" && auth != expected {
			http.Error(w, "unauthorized tunnel access", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

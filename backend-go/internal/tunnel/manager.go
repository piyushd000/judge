// Package tunnel exposes the mobile-tunnel status and an auth middleware for
// tunnel-forwarded requests.
package tunnel

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net"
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
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "unavailable"
	}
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

// AuthMiddleware enforces the bearer token for requests that did NOT originate
// from a local browser tab:
//   - loopback requests WITHOUT X-Forwarded-For are local UI traffic -> allowed
//   - loopback requests WITH X-Forwarded-For came through a tunnel/proxy (which
//     connects to 127.0.0.1) -> token required
//   - any non-loopback peer -> token required
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded := r.Header.Get("X-Forwarded-For")
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		isLoopback := host == "127.0.0.1" || host == "::1" || host == "localhost"

		if isLoopback && forwarded == "" {
			next.ServeHTTP(w, r)
			return
		}

		mu.RLock()
		expected := status.Token
		mu.RUnlock()

		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if auth == "" {
			auth = r.Header.Get("X-Judge-Token")
		}
		if expected == "" || subtle.ConstantTimeCompare([]byte(auth), []byte(expected)) != 1 {
			http.Error(w, "unauthorized tunnel access", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package providers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// streamSSE performs a POST and invokes fn for each SSE "data:" payload line.
// It is the shared plumbing for OpenAI-compatible and Anthropic streaming.
func streamSSE(ctx context.Context, client *http.Client, url string, headers map[string]string, payload interface{}, fn func(dataLine string) error) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errText, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return &HTTPError{Status: resp.StatusCode, Body: string(errText)}
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 256*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := line[6:]
		if err := fn(data); err != nil {
			return err
		}
	}
	return scanner.Err()
}

type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%d: %s", e.Status, e.Body)
}

func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// newStreamHTTPClient is used for SSE streams: no total deadline (a long
// completion must not be cut off at 120s); cancellation comes from the request
// context, and ResponseHeaderTimeout still fails fast on dead endpoints.
func newStreamHTTPClient() *http.Client {
	return &http.Client{Transport: &http.Transport{
		ResponseHeaderTimeout: 60 * time.Second,
		IdleConnTimeout:       120 * time.Second,
	}}
}

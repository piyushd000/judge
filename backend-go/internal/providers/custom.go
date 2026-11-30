package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// newJSONRequest builds a GET request with arbitrary headers.
func newJSONRequest(url string, headers map[string]string) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

type CustomCompatibleAdapter struct{}

func (a *CustomCompatibleAdapter) ID() string          { return "custom" }
func (a *CustomCompatibleAdapter) DisplayName() string { return "Custom / Local (OpenAI-compatible)" }
func (a *CustomCompatibleAdapter) DefaultModels() []string {
	return []string{"llama3:latest", "mistral:latest", "qwen2.5:latest"}
}

func (a *CustomCompatibleAdapter) EstimateCost(modelID string, inputTokens, outputTokens int) float64 {
	// Local / custom is typically free / self-hosted.
	return 0.0
}

func (a *CustomCompatibleAdapter) TestConnection(apiKey, baseURL string) bool {
	if baseURL == "" {
		return false
	}
	req, err := newJSONRequest(strings.TrimRight(baseURL, "/")+"/models", authHeaders(apiKey))
	if err != nil {
		return false
	}
	resp, err := newHTTPClient(5 * time.Second).Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func authHeaders(apiKey string) map[string]string {
	h := map[string]string{}
	if apiKey != "" {
		h["Authorization"] = "Bearer " + apiKey
	}
	return h
}

func (a *CustomCompatibleAdapter) ListModels(apiKey, baseURL string) []string {
	if baseURL == "" {
		return a.DefaultModels()
	}
	req, err := newJSONRequest(strings.TrimRight(baseURL, "/")+"/models", authHeaders(apiKey))
	if err != nil {
		return a.DefaultModels()
	}
	resp, err := newHTTPClient(5 * time.Second).Do(req)
	if err != nil {
		return a.DefaultModels()
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		var parsed struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err == nil && len(parsed.Data) > 0 {
			out := []string{}
			for _, m := range parsed.Data {
				out = append(out, m.ID)
			}
			return out
		}
	}
	return a.DefaultModels()
}

func (a *CustomCompatibleAdapter) StreamChat(ctx context.Context, p ChatParams, fn func(StreamChunk) error) error {
	if p.BaseURL == "" {
		return fmt.Errorf("Custom endpoint requires a Base URL (e.g., http://localhost:11434/v1)")
	}
	url := strings.TrimRight(p.BaseURL, "/") + "/chat/completions"
	headers := authHeaders(p.APIKey)

	payload := map[string]interface{}{
		"model":       p.ModelID,
		"messages":    p.Messages,
		"temperature": p.Temperature,
		"stream":      true,
	}
	if p.MaxTokens > 0 {
		payload["max_tokens"] = p.MaxTokens
	}

	client := newHTTPClient(120 * time.Second)
	err := streamSSE(ctx, client, url, headers, payload, func(line string) error {
		if line == "[DONE]" {
			return ErrStop
		}
		var parsed struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(line), &parsed); err != nil {
			return nil
		}
		if len(parsed.Choices) > 0 {
			var finish string
			if parsed.Choices[0].FinishReason != nil {
				finish = *parsed.Choices[0].FinishReason
			}
			return fn(StreamChunk{DeltaText: parsed.Choices[0].Delta.Content, FinishReason: finish})
		}
		return nil
	})
	if err != nil {
		if he, ok := err.(*HTTPError); ok {
			return fmt.Errorf("Custom API error (%d): %s", he.Status, he.Body)
		}
		if err == ErrStop || ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("Custom endpoint error: %v", err)
	}
	return nil
}

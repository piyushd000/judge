package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type AnthropicAdapter struct{}

func (a *AnthropicAdapter) ID() string          { return "anthropic" }
func (a *AnthropicAdapter) DisplayName() string { return "Anthropic" }
func (a *AnthropicAdapter) DefaultModels() []string {
	return []string{"claude-3-7-sonnet", "claude-3-5-sonnet-20241022", "claude-3-5-haiku", "claude-3-opus-20240229"}
}

func (a *AnthropicAdapter) EstimateCost(modelID string, inputTokens, outputTokens int) float64 {
	m := strings.ToLower(modelID)
	p := ModelPricing{3.00, 15.00}
	switch {
	case strings.Contains(m, "haiku"):
		p = ModelPricing{0.80, 4.00}
	case strings.Contains(m, "sonnet"):
		p = ModelPricing{3.00, 15.00}
	case strings.Contains(m, "opus"):
		p = ModelPricing{15.00, 75.00}
	}
	return estimateCost(p, inputTokens, outputTokens)
}

func anthropicBase(baseURL string) string {
	if baseURL != "" {
		return strings.TrimRight(baseURL, "/")
	}
	return "https://api.anthropic.com/v1"
}

func (a *AnthropicAdapter) TestConnection(apiKey, baseURL string) bool {
	client := newHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, anthropicBase(baseURL)+"/models", nil)
	if err != nil {
		return false
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (a *AnthropicAdapter) ListModels(apiKey, baseURL string) []string {
	client := newHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, anthropicBase(baseURL)+"/models", nil)
	if err != nil {
		return a.DefaultModels()
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := client.Do(req)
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

func (a *AnthropicAdapter) StreamChat(ctx context.Context, p ChatParams, fn func(StreamChunk) error) error {
	url := anthropicBase(p.BaseURL) + "/messages"
	headers := map[string]string{
		"x-api-key":         p.APIKey,
		"anthropic-version": "2023-06-01",
	}

	// Extract system message, reformat the rest.
	systemPrompt := ""
	formatted := []Message{}
	for _, msg := range p.Messages {
		if msg.Role == "system" {
			systemPrompt = msg.Content
		} else {
			formatted = append(formatted, Message{Role: msg.Role, Content: msg.Content})
		}
	}
	if len(formatted) == 0 {
		formatted = []Message{{Role: "user", Content: "Hello"}}
	}

	maxTokens := p.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 4096
	}

	payload := map[string]interface{}{
		"model":       p.ModelID,
		"messages":    formatted,
		"max_tokens":  maxTokens,
		"temperature": p.Temperature,
		"stream":      true,
	}
	if systemPrompt != "" {
		payload["system"] = systemPrompt
	}

	client := newHTTPClient(120 * time.Second)
	err := streamSSE(ctx, client, url, headers, payload, func(line string) error {
		var parsed struct {
			Type string `json:"type"`
			Message struct {
				Usage struct {
					InputTokens int `json:"input_tokens"`
				} `json:"usage"`
			} `json:"message"`
			Delta struct {
				Type       string `json:"type"`
				Text       string `json:"text"`
				StopReason string `json:"stop_reason"`
			} `json:"delta"`
			Usage struct {
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &parsed); err != nil {
			return nil
		}

		switch parsed.Type {
		case "message_start":
			v := parsed.Message.Usage.InputTokens
			return fn(StreamChunk{InputTokens: &v})
		case "content_block_delta":
			if parsed.Delta.Type == "text_delta" {
				return fn(StreamChunk{DeltaText: parsed.Delta.Text})
			}
		case "message_delta":
			out := parsed.Usage.OutputTokens
			return fn(StreamChunk{OutputTokens: &out, FinishReason: parsed.Delta.StopReason})
		case "error":
			msg := parsed.Error.Message
			if msg == "" {
				msg = "Unknown Anthropic error"
			}
			return fn(StreamChunk{Error: msg})
		}
		return nil
	})
	if err != nil {
		if he, ok := err.(*HTTPError); ok {
			return fmt.Errorf("Anthropic error (%d): %s", he.Status, he.Body)
		}
		if err == ErrStop || ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("Anthropic connection error: %v", err)
	}
	return nil
}

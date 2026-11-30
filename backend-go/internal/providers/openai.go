package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type OpenAIAdapter struct{}

func (a *OpenAIAdapter) ID() string          { return "openai" }
func (a *OpenAIAdapter) DisplayName() string { return "OpenAI" }
func (a *OpenAIAdapter) DefaultModels() []string {
	return []string{"gpt-4o", "gpt-4o-mini", "o1", "o3-mini"}
}

func (a *OpenAIAdapter) EstimateCost(modelID string, inputTokens, outputTokens int) float64 {
	m := strings.ToLower(modelID)
	p := baselinePricing()
	switch {
	case strings.Contains(m, "gpt-4o-mini"):
		p = ModelPricing{0.15, 0.60}
	case strings.Contains(m, "gpt-4o"):
		p = ModelPricing{2.50, 10.00}
	case strings.Contains(m, "o1"):
		p = ModelPricing{15.00, 60.00}
	case strings.Contains(m, "o3-mini"):
		p = ModelPricing{1.10, 4.40}
	}
	return estimateCost(p, inputTokens, outputTokens)
}

func openaiBase(baseURL string) string {
	if baseURL != "" {
		return strings.TrimRight(baseURL, "/")
	}
	return "https://api.openai.com/v1"
}

func (a *OpenAIAdapter) TestConnection(apiKey, baseURL string) bool {
	client := newHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, openaiBase(baseURL)+"/models", nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (a *OpenAIAdapter) ListModels(apiKey, baseURL string) []string {
	client := newHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, openaiBase(baseURL)+"/models", nil)
	if err != nil {
		return a.DefaultModels()
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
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
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err == nil {
			var out []string
			for _, m := range parsed.Data {
				if strings.Contains(m.ID, "gpt") || strings.Contains(m.ID, "o1") || strings.Contains(m.ID, "o3") {
					out = append(out, m.ID)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return a.DefaultModels()
}

type openaiStreamPayload struct {
	Model    string        `json:"model"`
	Messages []Message     `json:"messages"`
	Stream   bool          `json:"stream"`
	StreamOptions map[string]interface{} `json:"stream_options,omitempty"`
	Temperature *float64         `json:"temperature,omitempty"`
	MaxCompletionTokens *int     `json:"max_completion_tokens,omitempty"`
}

func (a *OpenAIAdapter) StreamChat(ctx context.Context, p ChatParams, fn func(StreamChunk) error) error {
	url := openaiBase(p.BaseURL) + "/chat/completions"
	headers := map[string]string{"Authorization": "Bearer " + p.APIKey}

	m := strings.ToLower(p.ModelID)
	payload := openaiStreamPayload{
		Model:  p.ModelID,
		Messages: p.Messages,
		Stream: true,
		StreamOptions: map[string]interface{}{"include_usage": true},
	}
	if !strings.Contains(m, "o1") && !strings.Contains(m, "o3") {
		payload.Temperature = &p.Temperature
	}
	if p.MaxTokens > 0 {
		payload.MaxCompletionTokens = &p.MaxTokens
	}

	client := newHTTPClient(120 * time.Second)
	err := streamSSE(ctx, client, url, headers, payload, func(line string) error {
		if line == "[DONE]" {
			return ErrStop
		}
		var parsed struct {
			Usage *struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(line), &parsed); err != nil {
			return nil // ignore malformed lines, like the Python version
		}

		var inTok, outTok *int
		var finish string
		if parsed.Usage != nil {
			v := parsed.Usage.PromptTokens
			inTok = &v
			w := parsed.Usage.CompletionTokens
			outTok = &w
		}
		if len(parsed.Choices) > 0 {
			text := parsed.Choices[0].Delta.Content
			if parsed.Choices[0].FinishReason != nil {
				finish = *parsed.Choices[0].FinishReason
			}
			if text != "" || finish != "" || inTok != nil {
				return fn(StreamChunk{DeltaText: text, InputTokens: inTok, OutputTokens: outTok, FinishReason: finish})
			}
		} else if inTok != nil {
			return fn(StreamChunk{InputTokens: inTok, OutputTokens: outTok})
		}
		return nil
	})
	if err != nil {
		if he, ok := err.(*HTTPError); ok {
			return fmt.Errorf("OpenAI error (%d): %s", he.Status, he.Body)
		}
		if err == ErrStop || ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("OpenAI connection error: %v", err)
	}
	return nil
}

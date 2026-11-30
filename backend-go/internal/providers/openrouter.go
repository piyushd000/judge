package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type OpenRouterAdapter struct{}

func (a *OpenRouterAdapter) ID() string          { return "openrouter" }
func (a *OpenRouterAdapter) DisplayName() string { return "OpenRouter" }
func (a *OpenRouterAdapter) DefaultModels() []string {
	return []string{
		"anthropic/claude-3.7-sonnet",
		"openai/gpt-4o",
		"google/gemini-2.0-flash-001",
		"deepseek/deepseek-r1",
		"meta-llama/llama-3.3-70b-instruct",
	}
}

func (a *OpenRouterAdapter) EstimateCost(modelID string, inputTokens, outputTokens int) float64 {
	return estimateCost(baselinePricing(), inputTokens, outputTokens)
}

func (a *OpenRouterAdapter) TestConnection(apiKey, baseURL string) bool {
	req, err := newJSONRequest("https://openrouter.ai/api/v1/auth/key", map[string]string{"Authorization": "Bearer " + apiKey})
	if err != nil {
		return false
	}
	resp, err := newHTTPClient(10*time.Second).Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}

func (a *OpenRouterAdapter) ListModels(apiKey, baseURL string) []string {
	req, err := newJSONRequest("https://openrouter.ai/api/v1/models", map[string]string{"Authorization": "Bearer " + apiKey})
	if err != nil {
		return a.DefaultModels()
	}
	resp, err := newHTTPClient(10 * time.Second).Do(req)
	if err != nil {
		return a.DefaultModels()
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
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
			if len(out) > 50 {
				out = out[:50]
			}
			return out
		}
	}
	return a.DefaultModels()
}

func (a *OpenRouterAdapter) StreamChat(ctx context.Context, p ChatParams, fn func(StreamChunk) error) error {
	base := p.BaseURL
	if base == "" {
		base = "https://openrouter.ai/api/v1"
	}
	url := strings.TrimRight(base, "/") + "/chat/completions"
	headers := map[string]string{
		"Authorization": "Bearer " + p.APIKey,
		"HTTP-Referer":  "https://github.com/piyushd000/judge",
		"X-Title":       "Judge AI Harness",
	}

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
			return nil
		}

		var inTok, outTok *int
		if parsed.Usage != nil {
			v := parsed.Usage.PromptTokens
			inTok = &v
			w := parsed.Usage.CompletionTokens
			outTok = &w
		}
		if len(parsed.Choices) > 0 {
			text := parsed.Choices[0].Delta.Content
			var finish string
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
			return fmt.Errorf("OpenRouter error (%d): %s", he.Status, he.Body)
		}
		if err == ErrStop || ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("OpenRouter connection error: %v", err)
	}
	return nil
}

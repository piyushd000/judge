package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type GeminiAdapter struct{}

func (a *GeminiAdapter) ID() string          { return "gemini" }
func (a *GeminiAdapter) DisplayName() string { return "Google Gemini" }
func (a *GeminiAdapter) DefaultModels() []string {
	return []string{"gemini-2.5-pro", "gemini-2.0-flash", "gemini-1.5-pro", "gemini-1.5-flash"}
}

func (a *GeminiAdapter) EstimateCost(modelID string, inputTokens, outputTokens int) float64 {
	m := strings.ToLower(modelID)
	p := ModelPricing{1.25, 5.00}
	switch {
	case strings.Contains(m, "flash"):
		p = ModelPricing{0.075, 0.30}
	case strings.Contains(m, "2.5-pro"):
		p = ModelPricing{2.50, 10.00}
	case strings.Contains(m, "1.5-pro"):
		p = ModelPricing{1.25, 5.00}
	}
	return estimateCost(p, inputTokens, outputTokens)
}

func (a *GeminiAdapter) TestConnection(apiKey, baseURL string) bool {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models?key=%s", apiKey)
	client := newHTTPClient(10 * time.Second)
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (a *GeminiAdapter) ListModels(apiKey, baseURL string) []string {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models?key=%s", apiKey)
	client := newHTTPClient(10 * time.Second)
	resp, err := client.Get(url)
	if err != nil {
		return a.DefaultModels()
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		var parsed struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err == nil {
			out := []string{}
			for _, m := range parsed.Models {
				name := strings.Replace(m.Name, "models/", "", 1)
				if strings.Contains(name, "gemini") {
					out = append(out, name)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return a.DefaultModels()
}

func (a *GeminiAdapter) StreamChat(ctx context.Context, p ChatParams, fn func(StreamChunk) error) error {
	cleanModel := strings.Replace(p.ModelID, "models/", "", 1)
	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?key=%s&alt=sse",
		cleanModel, p.APIKey)

	contents := []map[string]interface{}{}
	for _, msg := range p.Messages {
		role := "user"
		if msg.Role == "assistant" || msg.Role == "model" {
			role = "model"
		}
		contents = append(contents, map[string]interface{}{
			"role":  role,
			"parts": []map[string]string{{"text": msg.Content}},
		})
	}

	genConfig := map[string]interface{}{"temperature": p.Temperature}
	if p.MaxTokens > 0 {
		genConfig["maxOutputTokens"] = p.MaxTokens
	}
	payload := map[string]interface{}{
		"contents":         contents,
		"generationConfig": genConfig,
	}

	client := newHTTPClient(120 * time.Second)
	err := streamSSE(ctx, client, url, map[string]string{}, payload, func(line string) error {
		var parsed struct {
			UsageMetadata struct {
				PromptTokenCount     *int `json:"promptTokenCount"`
				CandidatesTokenCount *int `json:"candidatesTokenCount"`
			} `json:"usageMetadata"`
			Candidates []struct {
				FinishReason string `json:"finishReason"`
				Content      struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal([]byte(line), &parsed); err != nil {
			return nil
		}

		inTok, outTok := parsed.UsageMetadata.PromptTokenCount, parsed.UsageMetadata.CandidatesTokenCount
		if len(parsed.Candidates) > 0 {
			cand := parsed.Candidates[0]
			var text string
			for _, part := range cand.Content.Parts {
				text += part.Text
			}
			if text != "" || cand.FinishReason != "" || inTok != nil {
				return fn(StreamChunk{DeltaText: text, InputTokens: inTok, OutputTokens: outTok, FinishReason: cand.FinishReason})
			}
		} else if inTok != nil {
			return fn(StreamChunk{InputTokens: inTok, OutputTokens: outTok})
		}
		return nil
	})
	if err != nil {
		if he, ok := err.(*HTTPError); ok {
			return fmt.Errorf("Gemini error (%d): %s", he.Status, he.Body)
		}
		if err == ErrStop || ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("Gemini connection error: %v", err)
	}
	return nil
}


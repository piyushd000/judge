// Package providers implements streaming chat adapters for the supported
// model providers.
package providers

import (
	"context"
)

// StreamChunk is one increment of a streaming chat response.
type StreamChunk struct {
	DeltaText    string
	InputTokens  *int
	OutputTokens *int
	FinishReason string
	Error        string
	ToolCall     map[string]interface{}
}

// ChatParams describes a single chat completion request.
type ChatParams struct {
	ModelID     string
	Messages    []Message
	APIKey      string
	BaseURL     string // may be empty
	Temperature float64
	MaxTokens   int // 0 = provider default
}

// Message is a single chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// errStop is returned by the consumer callback to stop consuming a stream.
var ErrStop = context.Canceled

// Adapter is a provider implementation.
type Adapter interface {
	ID() string
	DisplayName() string
	DefaultModels() []string

	// TestConnection verifies API key validity against the provider endpoint.
	TestConnection(apiKey, baseURL string) bool
	// ListModels fetches available models for this provider.
	ListModels(apiKey, baseURL string) []string
	// StreamChat streams chat completions, invoking fn for each chunk.
	// Returning ErrStop from fn terminates the stream cleanly.
	StreamChat(ctx context.Context, p ChatParams, fn func(StreamChunk) error) error

	// EstimateCost estimates the USD cost based on token counts.
	EstimateCost(modelID string, inputTokens, outputTokens int) float64
}

type ModelPricing struct {
	InputPerMillion  float64
	OutputPerMillion float64
}

// baselinePricing is the shared fallback ($2.50 / $10.00 per M tokens).
func baselinePricing() ModelPricing {
	return ModelPricing{InputPerMillion: 2.50, OutputPerMillion: 10.00}
}

func estimateCost(p ModelPricing, inputTokens, outputTokens int) float64 {
	cost := float64(inputTokens)*p.InputPerMillion/1_000_000.0 +
		float64(outputTokens)*p.OutputPerMillion/1_000_000.0
	return round(cost, 6)
}

func round(v float64, digits int) float64 {
	pow := 1.0
	for i := 0; i < digits; i++ {
		pow *= 10
	}
	return float64(int64(v*pow+0.5)) / pow
}

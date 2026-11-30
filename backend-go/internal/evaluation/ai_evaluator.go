package evaluation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"judge/internal/keystore"
	"judge/internal/providers"
)

func isValidJSON(s string) bool {
	var v interface{}
	return json.Unmarshal([]byte(strings.TrimSpace(s)), &v) == nil
}

// AIEvaluator invokes an independent evaluator model to score and review
// outputs against a rubric.
type AIEvaluator struct{}

// EvaluateOutputs streams a comparative verdict from the evaluator model.
func (AIEvaluator) EvaluateOutputs(prompt string, outputs []map[string]string, evaluatorProviderID, evaluatorModelID string) map[string]interface{} {
	adapter := providers.Get(evaluatorProviderID)
	if adapter == nil {
		return map[string]interface{}{"error": fmt.Sprintf("Evaluator provider %s not found", evaluatorProviderID)}
	}

	var sb strings.Builder
	sb.WriteString("You are an objective AI evaluation judge. Evaluate the following model responses to the user task.\n")
	sb.WriteString("Score each model from 1.0 to 10.0 across:\n")
	sb.WriteString("1. Instruction Adherence\n2. Accuracy & Completeness\n3. Code & Reasoning Quality\n4. Conciseness & Efficiency\n\n")
	sb.WriteString("User Prompt:\n" + prompt + "\n\n")
	for i, item := range outputs {
		out := item["output"]
		if len(out) > 1500 {
			out = out[:1500]
		}
		sb.WriteString(fmt.Sprintf("--- Model %d (%s) Output ---\n%s\n\n", i+1, item["model_id"], out))
	}
	sb.WriteString("Provide your verdict with scores, pros/cons, and recommended winner.")

	apiKey := ""
	if k := keystore.Store.GetKey(evaluatorProviderID); k != nil {
		apiKey = *k
	}
	baseURL := ""
	if b := keystore.Store.GetBaseURL(evaluatorProviderID); b != nil {
		baseURL = *b
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	critique := ""
	streamErr := ""
	err := adapter.StreamChat(ctx, providers.ChatParams{
		ModelID:     evaluatorModelID,
		Messages:    []providers.Message{{Role: "user", Content: sb.String()}},
		APIKey:      apiKey,
		BaseURL:     baseURL,
		Temperature: 0.2,
	}, func(chunk providers.StreamChunk) error {
		if chunk.Error != "" {
			streamErr = chunk.Error
			cancel()
			return providers.ErrStop
		}
		critique += chunk.DeltaText
		return nil
	})
	if streamErr != "" {
		return map[string]interface{}{"error": streamErr}
	}
	if err != nil && critique == "" {
		return map[string]interface{}{"error": err.Error()}
	}
	return map[string]interface{}{"evaluator_model": evaluatorModelID, "verdict": critique}
}

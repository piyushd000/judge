package api

import (
	"net/http"

	"judge/internal/db"
	"judge/internal/evaluation"
	"judge/internal/models"
)

// GetSessionEvaluations GET /api/evaluation/{session_id}
func GetSessionEvaluations(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 404, "Session not found")
		return
	}

	evals, err := db.DB.GetEvaluations(sessionID)
	if err != nil {
		apiError(w, 500, "Failed to load evaluations")
		return
	}
	metrics := evaluation.Compare(sess.Executions)

	// Automated checks on outputs
	automatedChecks := map[string]interface{}{}
	auto := evaluation.AutomatedEvaluator{}
	for _, ex := range sess.Executions {
		if ex.FinalOutput != "" {
			automatedChecks[ex.ID] = map[string]interface{}{
				"python": auto.ValidatePythonCode(ex.FinalOutput),
				"json":   auto.ValidateJSONOutput(ex.FinalOutput),
			}
		}
	}

	writeJSON(w, 200, map[string]interface{}{
		"evaluations":       evals,
		"metrics_comparison": metrics,
		"automated_checks":  automatedChecks,
	})
}

// SubmitEvaluation POST /api/evaluation/{session_id}
func SubmitEvaluation(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 404, "Session not found")
		return
	}

	var data struct {
		ExecutionID   *string  `json:"execution_id"`
		EvaluatorType string   `json:"evaluator_type"`
		MetricName    string   `json:"metric_name"`
		Score         *float64 `json:"score"`
		Feedback      *string  `json:"feedback"`
	}
	if err := decodeJSON(r, &data); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}

	eval := models.Evaluation{
		ID:            newUUID(),
		SessionID:     sessionID,
		ExecutionID:   data.ExecutionID,
		EvaluatorType: data.EvaluatorType,
		MetricName:    data.MetricName,
		Score:         data.Score,
		Feedback:      data.Feedback,
	}
	if err := db.DB.AddEvaluation(&eval); err != nil {
		apiError(w, 500, "Failed to save evaluation")
		return
	}
	writeJSON(w, 200, eval)
}

// RunAIJudge POST /api/evaluation/{session_id}/ai-judge
func RunAIJudge(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, err := db.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		apiError(w, 404, "Session not found")
		return
	}

	var req struct {
		EvaluatorProviderID string `json:"evaluator_provider_id"`
		EvaluatorModelID    string `json:"evaluator_model_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}
	if req.EvaluatorProviderID == "" {
		req.EvaluatorProviderID = "mock"
	}
	if req.EvaluatorModelID == "" {
		req.EvaluatorModelID = "judge-mock-reasoner"
	}

	outputs := []map[string]string{}
	for _, e := range sess.Executions {
		if e.FinalOutput != "" {
			outputs = append(outputs, map[string]string{
				"model_id": e.ProviderID + "/" + e.ModelID,
				"output":   e.FinalOutput,
			})
		}
	}
	if len(outputs) == 0 {
		apiError(w, 400, "No outputs available to evaluate")
		return
	}

	verdict := evaluation.AIEvaluator{}.EvaluateOutputs(sess.Prompt, outputs, req.EvaluatorProviderID, req.EvaluatorModelID)
	if errMsg, ok := verdict["error"]; ok {
		apiError(w, 500, errMsg.(string))
		return
	}

	eval := models.Evaluation{
		ID:            newUUID(),
		SessionID:     sessionID,
		ExecutionID:   nil,
		EvaluatorType: "ai",
		MetricName:    "comprehensive_verdict",
		Score:         nil,
	}
	if v, ok := verdict["verdict"].(string); ok {
		feedback := v
		eval.Feedback = &feedback
	}
	if err := db.DB.AddEvaluation(&eval); err != nil {
		apiError(w, 500, "Failed to save evaluation")
		return
	}
	writeJSON(w, 200, verdict)
}

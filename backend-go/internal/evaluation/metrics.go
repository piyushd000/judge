// Package evaluation provides objective comparison metrics, deterministic
// output checks and an independent AI judge.
package evaluation

import "judge/internal/models"

// MetricsComparator calculates objective comparison metrics across executions.
func Compare(executions []models.Execution) map[string]interface{} {
	if len(executions) == 0 {
		return map[string]interface{}{}
	}
	valid := []models.Execution{}
	for _, e := range executions {
		if e.Status == models.StatusCompleted {
			valid = append(valid, e)
		}
	}
	if len(valid) == 0 {
		return map[string]interface{}{"summary": "No completed executions to compare"}
	}

	fastest := valid[0]
	mostEconomical := valid[0]
	highestThroughput := valid[0]
	for _, e := range valid[1:] {
		if e.DurationMs < fastest.DurationMs {
			fastest = e
		}
		if e.EstimatedCost < mostEconomical.EstimatedCost {
			mostEconomical = e
		}
		throughput := func(x models.Execution) float64 {
			if x.DurationMs <= 0 {
				return 0
			}
			return float64(x.OutputTokens) / (x.DurationMs / 1000.0)
		}
		if throughput(e) > throughput(highestThroughput) {
			highestThroughput = e
		}
	}

	rankings := []map[string]interface{}{}
	for _, e := range valid {
		speed := 0.0
		if e.DurationMs > 0 {
			speed = round(float64(e.OutputTokens)/(e.DurationMs/1000.0), 1)
		}
		rankings = append(rankings, map[string]interface{}{
			"model_id":        e.ModelID,
			"provider_id":     e.ProviderID,
			"duration_ms":     e.DurationMs,
			"input_tokens":    e.InputTokens,
			"output_tokens":   e.OutputTokens,
			"estimated_cost":  e.EstimatedCost,
			"tokens_per_second": speed,
			"is_fastest":      e.ID == fastest.ID,
			"is_cheapest":     e.ID == mostEconomical.ID,
		})
	}

	return map[string]interface{}{
		"fastest_model":             fastest.ModelID,
		"cheapest_model":            mostEconomical.ModelID,
		"highest_throughput_model":  highestThroughput.ModelID,
		"rankings":                  rankings,
	}
}

func round(v float64, digits int) float64 {
	pow := 1.0
	for i := 0; i < digits; i++ {
		pow *= 10
	}
	return float64(int64(v*pow+0.5)) / pow
}

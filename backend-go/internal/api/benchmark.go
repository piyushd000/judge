package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"judge/internal/benchmarks"
	"judge/internal/db"
	"judge/internal/models"
)

// Benchmark runs are stored in memory (same as the Python version), bounded to
// the most recent maxBenchmarkRuns entries.
const maxBenchmarkRuns = 20

var (
	benchmarkRunsMu sync.RWMutex
	benchmarkRuns   = map[string]*benchmarks.RunResult{}
)

// resolveBenchmarkTasks maps a built-in level or a custom suite id to tasks.
func resolveBenchmarkTasks(level string) ([]*benchmarks.Task, error) {
	lvl := strings.ToLower(strings.TrimSpace(level))
	switch lvl {
	case "", "quick", "standard", "frontier":
		return benchmarks.GetTasksForLevel(lvl), nil
	}
	var tasksJSON string
	if err := db.DB.QueryRow(`SELECT tasks_json FROM custom_suites WHERE id = ?`, level).Scan(&tasksJSON); err != nil {
		return nil, fmt.Errorf("unknown benchmark level or suite id: %s", level)
	}
	var custom []CustomTask
	if err := json.Unmarshal([]byte(tasksJSON), &custom); err != nil || len(custom) == 0 {
		return nil, fmt.Errorf("custom suite %s has no valid tasks", level)
	}
	out := make([]*benchmarks.Task, 0, len(custom))
	for i, t := range custom {
		out = append(out, &benchmarks.Task{
			ID:             fmt.Sprintf("custom-%02d", i+1),
			Protocol:       "custom",
			Title:          fmt.Sprintf("Custom task %d", i+1),
			Difficulty:     "custom",
			Prompt:         t.Prompt,
			ExpectedAnswer: t.Expected,
		})
	}
	return out, nil
}

// storeRun inserts a run and evicts the oldest entries beyond the cap.
func storeRun(runID string, results *benchmarks.RunResult) {
	benchmarkRunsMu.Lock()
	defer benchmarkRunsMu.Unlock()
	benchmarkRuns[runID] = results
	for len(benchmarkRuns) > maxBenchmarkRuns {
		oldestID := ""
		oldest := results.Timestamp
		for id, r := range benchmarkRuns {
			if r.Timestamp < oldest {
				oldest = r.Timestamp
				oldestID = id
			}
		}
		if oldestID == "" {
			break
		}
		delete(benchmarkRuns, oldestID)
	}
}

// RunBenchmark POST /api/benchmark/run
func RunBenchmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Models      []models.ModelTarget `json:"models"`
		Level       string               `json:"level"`
		TargetScore float64              `json:"target_score"`
		MaxCostUSD  float64              `json:"max_cost_usd"`
	}
	if err := decodeJSON(r, &req); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}
	if len(req.Models) == 0 {
		apiError(w, 400, "At least one model is required to benchmark")
		return
	}
	if strings.TrimSpace(req.Level) == "" {
		req.Level = "quick"
	}

	tasks, err := resolveBenchmarkTasks(req.Level)
	if err != nil {
		apiError(w, 400, err.Error())
		return
	}
	if len(tasks) == 0 {
		apiError(w, 400, "No tasks resolved for the requested benchmark")
		return
	}

	runID := newUUID()
	runner := benchmarks.NewRunner(runID)
	results, err := runner.ExecuteBenchmarkTasks(req.Models, tasks, req.Level, req.MaxCostUSD, nil)
	if err != nil {
		apiError(w, 500, "Benchmark failed: "+err.Error())
		return
	}

	storeRun(runID, results)

	if req.TargetScore <= 0 {
		req.TargetScore = 80
	}

	type modelEval struct {
		ModelID string  `json:"model_id"`
		Score   float64 `json:"score"`
		CostUSD float64 `json:"cost_usd"`
		Passed  bool    `json:"passed"`
	}

	var evals []modelEval
	var totalCost float64
	var bestValueModel string
	bestValueCost := -1.0

	for _, entry := range results.Rankings {
		score := entry.OverallScore
		cost := entry.TotalCost
		totalCost += cost
		passed := score >= req.TargetScore
		evals = append(evals, modelEval{
			ModelID: entry.ModelID,
			Score:   score,
			CostUSD: cost,
			Passed:  passed,
		})
		if passed && (bestValueCost < 0 || cost < bestValueCost) {
			bestValueCost = cost
			bestValueModel = entry.ModelID
		}
	}

	costCapReached := req.MaxCostUSD > 0 && totalCost >= req.MaxCostUSD

	writeJSON(w, 200, map[string]interface{}{
		"run_id":           runID,
		"leaderboard":      results.Rankings,
		"evaluations":      evals,
		"target_score":     req.TargetScore,
		"max_cost_usd":     req.MaxCostUSD,
		"total_cost_usd":   totalCost,
		"cost_cap_reached": costCapReached,
		"best_value_model": bestValueModel,
	})
}

// GetBenchmarkResults GET /api/benchmark/{run_id}
func GetBenchmarkResults(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("run_id")
	benchmarkRunsMu.RLock()
	results, ok := benchmarkRuns[runID]
	benchmarkRunsMu.RUnlock()
	if !ok {
		apiError(w, 404, "Benchmark run not found")
		return
	}
	writeJSON(w, 200, results)
}

// ExportBenchmarkHTML GET /api/benchmark/{run_id}/export/html
func ExportBenchmarkHTML(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("run_id")
	benchmarkRunsMu.RLock()
	results, ok := benchmarkRuns[runID]
	benchmarkRunsMu.RUnlock()
	if !ok {
		apiError(w, 404, "Benchmark run not found")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=judge-benchmark-"+runID[:8]+".html")
	_, _ = w.Write([]byte(benchmarks.Reporter{}.GenerateHTMLReport(results)))
}

// ExportBenchmarkMarkdown GET /api/benchmark/{run_id}/export/markdown
func ExportBenchmarkMarkdown(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("run_id")
	benchmarkRunsMu.RLock()
	results, ok := benchmarkRuns[runID]
	benchmarkRunsMu.RUnlock()
	if !ok {
		apiError(w, 404, "Benchmark run not found")
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=judge-benchmark-"+runID[:8]+".md")
	_, _ = w.Write([]byte(benchmarks.Reporter{}.GenerateMarkdownReport(results)))
}

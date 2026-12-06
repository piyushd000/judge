package api

import (
	"net/http"

	"judge/internal/benchmarks"
	"judge/internal/models"
)

// ToolGenerateJudgeReport POST /api/tools/report
func ToolGenerateJudgeReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RunID string `json:"run_id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.RunID == "" {
		apiError(w, 400, "run_id is required")
		return
	}

	benchmarkRunsMu.RLock()
	results, ok := benchmarkRuns[req.RunID]
	benchmarkRunsMu.RUnlock()
	if !ok {
		apiError(w, 404, "Benchmark run not found")
		return
	}

	report := benchmarks.Reporter{}.GenerateMarkdownReport(results)
	writeJSON(w, 200, map[string]interface{}{
		"tool":   "generate_judge_report",
		"run_id": req.RunID,
		"winner": results.WinnerModel,
		"report": report,
	})
}

// ToolRunBenchmark POST /api/tools/benchmark
func ToolRunBenchmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Models []models.ModelTarget `json:"models"`
		Level  string               `json:"level"`
	}
	if err := decodeJSON(r, &req); err != nil || len(req.Models) == 0 {
		apiError(w, 400, "models are required")
		return
	}
	if req.Level == "" {
		req.Level = "quick"
	}

	tasks, err := resolveBenchmarkTasks(req.Level)
	if err != nil {
		apiError(w, 400, err.Error())
		return
	}

	runID := newUUID()
	results, err := benchmarks.NewRunner(runID).ExecuteBenchmarkTasks(req.Models, tasks, req.Level, 0, nil)
	if err != nil {
		apiError(w, 500, "Benchmark failed: "+err.Error())
		return
	}

	storeRun(runID, results)

	writeJSON(w, 200, map[string]interface{}{
		"tool":    "run_benchmark",
		"run_id":  runID,
		"results": results,
	})
}

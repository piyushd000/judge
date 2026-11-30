package api

import (
	"net/http"
	"sync"

	"judge/internal/benchmarks"
	"judge/internal/models"
)

// Benchmark runs are stored in memory (same as the Python version).
var (
	benchmarkRunsMu sync.RWMutex
	benchmarkRuns   = map[string]*benchmarks.RunResult{}
)

// RunBenchmark POST /api/benchmark/run
func RunBenchmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Models []models.ModelTarget `json:"models"`
		Level  string               `json:"level"`
	}
	if err := decodeJSON(r, &req); err != nil {
		apiError(w, 400, "Invalid request body")
		return
	}
	if len(req.Models) == 0 {
		apiError(w, 400, "At least one model is required to benchmark")
		return
	}
	if req.Level == "" {
		req.Level = "quick"
	}

	runID := newUUID()
	runner := benchmarks.NewRunner(runID)
	results, err := runner.ExecuteBenchmark(req.Models, req.Level, nil)
	if err != nil {
		apiError(w, 500, "Benchmark failed: "+err.Error())
		return
	}

	benchmarkRunsMu.Lock()
	benchmarkRuns[runID] = results
	benchmarkRunsMu.Unlock()

	writeJSON(w, 200, results)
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

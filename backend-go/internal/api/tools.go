package api

import (
	"bytes"
	"context"
	"net/http"
	"os/exec"
	"time"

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

	runID := newUUID()
	results, err := benchmarks.NewRunner(runID).ExecuteBenchmark(req.Models, req.Level, nil)
	if err != nil {
		apiError(w, 500, "Benchmark failed: "+err.Error())
		return
	}

	benchmarkRunsMu.Lock()
	benchmarkRuns[runID] = results
	benchmarkRunsMu.Unlock()

	writeJSON(w, 200, map[string]interface{}{
		"tool":    "run_benchmark",
		"run_id":  runID,
		"results": results,
	})
}

// ToolRunCommand POST /api/tools/command
func ToolRunCommand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Command string `json:"command"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Command == "" {
		apiError(w, 400, "command is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", "-c", req.Command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		exitCode = 1
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}

	writeJSON(w, 200, map[string]interface{}{
		"tool":      "run_command",
		"command":   req.Command,
		"exit_code": exitCode,
		"stdout":    stdout.String(),
		"stderr":    stderr.String(),
	})
}

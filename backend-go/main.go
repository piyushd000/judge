// Judge — AI Model & Agent Evaluation Harness (Go backend).
// This is the Go port of the original FastAPI backend, preserving the exact
// HTTP contract consumed by the React frontend.
package main

import (
	"log"
	"net/http"

	"judge/internal/api"
	"judge/internal/db"
	"judge/internal/keystore"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := db.Init(); err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer db.DB.Close()

	if err := keystore.Init(); err != nil {
		log.Fatalf("keystore init failed: %v", err)
	}

	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/health", api.Health)

	// Sessions
	mux.HandleFunc("POST /api/sessions", api.CreateSession)
	mux.HandleFunc("GET /api/sessions/{session_id}", api.GetSession)
	mux.HandleFunc("GET /api/sessions/{session_id}/stream", api.StreamSessionEvents)
	mux.HandleFunc("POST /api/sessions/{session_id}/cancel", api.CancelSession)
	mux.HandleFunc("POST /api/sessions/{session_id}/retry", api.RetrySession)

	// History
	mux.HandleFunc("GET /api/history", api.ListHistory)
	mux.HandleFunc("DELETE /api/history/{session_id}", api.DeleteHistorySession)

	// Providers
	mux.HandleFunc("GET /api/providers", api.ListProviders)
	mux.HandleFunc("POST /api/providers/key", api.SaveProviderKey)
	mux.HandleFunc("DELETE /api/providers/{provider_id}", api.RemoveProviderKey)
	mux.HandleFunc("POST /api/providers/test", api.TestProviderConnection)

	// Evaluation
	mux.HandleFunc("GET /api/evaluation/{session_id}", api.GetSessionEvaluations)
	mux.HandleFunc("POST /api/evaluation/{session_id}", api.SubmitEvaluation)
	mux.HandleFunc("POST /api/evaluation/{session_id}/ai-judge", api.RunAIJudge)

	// Attachments
	mux.HandleFunc("POST /api/attachments/upload", api.UploadAttachment)
	mux.HandleFunc("GET /api/attachments/{att_id}", api.GetAttachment)

	// Benchmark
	mux.HandleFunc("POST /api/benchmark/run", api.RunBenchmark)
	mux.HandleFunc("GET /api/benchmark/suites", api.ListCustomSuites)
	mux.HandleFunc("POST /api/benchmark/suites", api.CreateCustomSuite)
	mux.HandleFunc("DELETE /api/benchmark/suites/{id}", api.DeleteCustomSuite)
	mux.HandleFunc("GET /api/benchmark/{run_id}", api.GetBenchmarkResults)
	mux.HandleFunc("GET /api/benchmark/{run_id}/export/html", api.ExportBenchmarkHTML)
	mux.HandleFunc("GET /api/benchmark/{run_id}/export/markdown", api.ExportBenchmarkMarkdown)

	// Local Models (Hugging Face / URL)
	mux.HandleFunc("GET /api/models/local", api.ListLocalModels)
	mux.HandleFunc("POST /api/models/download", api.DownloadLocalModel)
	mux.HandleFunc("POST /api/models/local/{id}/start", api.StartLocalModel)
	mux.HandleFunc("POST /api/models/local/{id}/stop", api.StopLocalModel)
	mux.HandleFunc("DELETE /api/models/local/{id}", api.DeleteLocalModel)

	// Judge AI Tools
	mux.HandleFunc("POST /api/tools/report", api.ToolGenerateJudgeReport)
	mux.HandleFunc("POST /api/tools/benchmark", api.ToolRunBenchmark)
	mux.HandleFunc("POST /api/tools/command", api.ToolRunCommand)

	log.Println("JUDGE Engine API (Go) listening on http://127.0.0.1:8000")
	if err := http.ListenAndServe("127.0.0.1:8000", corsMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

package benchmarks

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"judge/internal/keystore"
	"judge/internal/models"
	"judge/internal/providers"
)

// TaskResult is the verification outcome of one task on one model.
type TaskResult struct {
	TaskID      string  `json:"task_id"`
	Title       string  `json:"title"`
	Protocol    string  `json:"protocol"`
	Passed      bool    `json:"passed"`
	Output      string  `json:"output"`
	Proof       string  `json:"proof"`
	DurationMs  float64 `json:"duration_ms"`
	OutputTokens int    `json:"output_tokens"`
	Cost        float64 `json:"cost"`
}

// Ranking is the leaderboard entry for one model.
type Ranking struct {
	ModelKey           string                 `json:"model_key"`
	ModelID            string                 `json:"model_id"`
	ProviderID         string                 `json:"provider_id"`
	DisplayName        string                 `json:"display_name"`
	OverallScore       float64                `json:"overall_score"`
	PassedCount        int                    `json:"passed_count"`
	TotalCount         int                    `json:"total_count"`
	DomainScores       map[string]float64     `json:"domain_scores"`
	SpeedTokensPerSec  float64                `json:"speed_tokens_per_sec"`
	TotalDurationSec   float64                `json:"total_duration_sec"`
	TotalCost          float64                `json:"total_cost"`
	TaskResults        []TaskResult           `json:"task_results"`
}

// RunResult is the full benchmark outcome returned to the frontend.
type RunResult struct {
	RunID           string    `json:"run_id"`
	Timestamp       float64   `json:"timestamp"`
	Level           string    `json:"level"`
	TotalTasks      int       `json:"total_tasks"`
	TotalElapsedSec float64   `json:"total_elapsed_sec"`
	WinnerModel     string    `json:"winner_model"`
	Rankings        []Ranking `json:"rankings"`
}

// Progress describes per-task progress for UI feedback.
type Progress struct {
	RunID       string `json:"run_id"`
	TaskIndex   int    `json:"task_index"`
	TotalTasks  int    `json:"total_tasks"`
	CurrentTask string `json:"current_task"`
	Protocol    string `json:"protocol"`
	Status      string `json:"status"`
}

// ProgressCallback receives progress updates as the run advances.
type ProgressCallback func(Progress)

// perTaskTimeout bounds a single model/task call so one stalled provider can
// never hang the whole benchmark or the HTTP handler.
const perTaskTimeout = 5 * time.Minute

type modelStats struct {
	providerID        string
	modelID           string
	displayName       string
	totalPassed       int
	protocolPassed    map[string]int
	protocolTotal     map[string]int
	totalDurationMs   float64
	totalOutputTokens int
	totalCost         float64
	taskResults       []TaskResult
}

// Runner orchestrates standardized multi-model benchmarking protocols.
type Runner struct {
	RunID string
}

func NewRunner(runID string) *Runner { return &Runner{RunID: runID} }

// ExecuteBenchmark runs all tasks for the level across all models in parallel.
func (r *Runner) ExecuteBenchmark(targets []models.ModelTarget, level string, progress ProgressCallback) (*RunResult, error) {
	return r.ExecuteBenchmarkTasks(targets, GetTasksForLevel(level), level, 0, progress)
}

// ExecuteBenchmarkTasks runs an explicit task list (used for built-in levels
// and for user-defined custom suites). maxCostUSD > 0 stops the run early
// when the accumulated cost reaches the cap (remaining tasks are skipped).
func (r *Runner) ExecuteBenchmarkTasks(targets []models.ModelTarget, tasks []*Task, level string, maxCostUSD float64, progress ProgressCallback) (*RunResult, error) {
	verifier := Verifier{}
	totalTasks := len(tasks)
	start := time.Now()

	stats := make([]*modelStats, len(targets))
	for i, m := range targets {
		name := m.ModelID
		if m.DisplayName != nil && *m.DisplayName != "" {
			name = *m.DisplayName
		}
		stats[i] = &modelStats{
			providerID:     m.ProviderID,
			modelID:        m.ModelID,
			displayName:    name,
			protocolPassed: map[string]int{"humaneval": 0, "gsm8k": 0, "mmlu": 0, "ifeval": 0, "custom": 0},
			protocolTotal:  map[string]int{"humaneval": 0, "gsm8k": 0, "mmlu": 0, "ifeval": 0, "custom": 0},
		}
	}

	for taskIdx, task := range tasks {
		if progress != nil {
			progress(Progress{
				RunID: r.RunID, TaskIndex: taskIdx + 1, TotalTasks: totalTasks,
				CurrentTask: task.Title, Protocol: task.Protocol, Status: "evaluating",
			})
		}

		// Run this task across all models in parallel.
		results := make([]*TaskResult, len(targets))
		var wg sync.WaitGroup
		for i := range targets {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				res, err := r.runTaskOnModel(&targets[i], task, verifier)
				if err != nil {
					results[i] = &TaskResult{
						TaskID: task.ID, Title: task.Title, Protocol: task.Protocol,
						Passed: false, Output: "Error: " + err.Error(),
						Proof: "Exception raised: " + err.Error(),
					}
				} else {
					results[i] = res
				}
			}(i)
		}
		wg.Wait()

		for i := range targets {
			s := stats[i]
			res := results[i]
			s.protocolTotal[task.Protocol]++
			if res.Passed {
				s.totalPassed++
				s.protocolPassed[task.Protocol]++
			}
			s.totalDurationMs += res.DurationMs
			s.totalOutputTokens += res.OutputTokens
			s.totalCost += res.Cost
			s.taskResults = append(s.taskResults, *res)
		}

		// Enforce the cost cap during the run (not just after it): skip the
		// remaining tasks once the accumulated cost reaches the limit.
		if maxCostUSD > 0 {
			spent := 0.0
			for _, s := range stats {
				spent += s.totalCost
			}
			if spent >= maxCostUSD {
				for _, t := range tasks[taskIdx+1:] {
					for i := range targets {
						s := stats[i]
						s.protocolTotal[t.Protocol]++
						s.taskResults = append(s.taskResults, TaskResult{
							TaskID: t.ID, Title: t.Title, Protocol: t.Protocol,
							Passed: false, Proof: "Skipped: cost cap reached",
						})
					}
				}
				break
			}
		}
	}

	totalElapsed := time.Since(start).Seconds()

	rankings := []Ranking{}
	for i, m := range targets {
		_ = m
		s := stats[i]
		overall := 0.0
		if totalTasks > 0 {
			overall = round1(float64(s.totalPassed) / float64(totalTasks) * 100.0)
		}
		speed := 0.0
		if s.totalDurationMs > 0 {
			speed = round1(float64(s.totalOutputTokens) / (s.totalDurationMs / 1000.0))
		}
		domain := map[string]float64{}
		for proto, tot := range s.protocolTotal {
			if tot > 0 {
				domain[proto] = round1(float64(s.protocolPassed[proto]) / float64(tot) * 100.0)
			} else {
				domain[proto] = 0.0
			}
		}
		rankings = append(rankings, Ranking{
			ModelKey: m.ProviderID + "/" + m.ModelID, ModelID: s.modelID, ProviderID: s.providerID,
			DisplayName: s.displayName, OverallScore: overall,
			PassedCount: s.totalPassed, TotalCount: totalTasks,
			DomainScores: domain, SpeedTokensPerSec: speed,
			TotalDurationSec: round2(s.totalDurationMs / 1000.0),
			TotalCost: roundN(s.totalCost, 5),
			TaskResults: s.taskResults,
		})
	}

	sort.SliceStable(rankings, func(i, j int) bool {
		if rankings[i].OverallScore != rankings[j].OverallScore {
			return rankings[i].OverallScore > rankings[j].OverallScore
		}
		return rankings[i].SpeedTokensPerSec > rankings[j].SpeedTokensPerSec
	})

	winner := "None"
	if len(rankings) > 0 {
		winner = rankings[0].DisplayName
	}

	return &RunResult{
		RunID: r.RunID, Timestamp: float64(time.Now().UnixNano()) / 1e9,
		Level: level, TotalTasks: totalTasks, TotalElapsedSec: round2(totalElapsed),
		WinnerModel: winner, Rankings: rankings,
	}, nil
}

func (r *Runner) runTaskOnModel(m *models.ModelTarget, task *Task, verifier Verifier) (*TaskResult, error) {
	adapter := providers.Get(m.ProviderID)
	if adapter == nil {
		return nil, fmt.Errorf("Provider %s not found", m.ProviderID)
	}

	apiKey := ""
	if k := keystore.Store.GetKey(m.ProviderID); k != nil {
		apiKey = *k
	}
	baseURL := ""
	if m.CustomEndpoint != nil && *m.CustomEndpoint != "" {
		baseURL = *m.CustomEndpoint
	} else if b := keystore.Store.GetBaseURL(m.ProviderID); b != nil {
		baseURL = *b
	}

	start := time.Now()
	accumulated := ""
	inTokens, outTokens := 0, 0

	if m.ProviderID == "mock" {
		// The mock provider is a UI demo: it synthesizes correct answers.
		// Results are explicitly labelled SIMULATED so nobody mistakes them
		// for real benchmark data.
		time.Sleep(50 * time.Millisecond)
		switch task.Protocol {
		case "humaneval":
			if strings.Contains(task.Prompt, "has_close_elements") {
				accumulated = "```python\ndef has_close_elements(numbers, threshold):\n    for i in range(len(numbers)):\n        for j in range(i + 1, len(numbers)):\n            if abs(numbers[i] - numbers[j]) < threshold:\n                return True\n    return False\n```"
			} else {
				accumulated = "```python\ndef solve(*args): return True\n```"
			}
		case "gsm8k":
			accumulated = fmt.Sprintf("Calculating step by step: %v.\n#### %v", task.ExpectedAnswer, task.ExpectedAnswer)
		case "mmlu":
			accumulated = fmt.Sprintf("The correct choice is **%v** based on rigorous deductive proof.", task.ExpectedAnswer)
		case "ifeval":
			if _, ok := task.Rules["no_letter"]; ok {
				accumulated = "Water is essential for life on Earth."
			} else if _, ok := task.Rules["line_prefix"]; ok {
				accumulated = "PRINCIPLE: Write tests\nPRINCIPLE: Keep it simple\nPRINCIPLE: Review code"
			} else {
				accumulated = "Correct constraint following."
			}
		case "custom":
			accumulated = fmt.Sprintf("%v", task.ExpectedAnswer)
		}
		outTokens = len(strings.Fields(accumulated))
		inTokens = 25
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), perTaskTimeout)
		defer cancel()
		err := adapter.StreamChat(ctx, providers.ChatParams{
			ModelID:     m.ModelID,
			Messages:    []providers.Message{{Role: "user", Content: task.Prompt}},
			APIKey:      apiKey,
			BaseURL:     baseURL,
			Temperature: 0.0,
		}, func(chunk providers.StreamChunk) error {
			if chunk.DeltaText != "" {
				accumulated += chunk.DeltaText
			}
			if chunk.InputTokens != nil {
				inTokens = *chunk.InputTokens
			}
			if chunk.OutputTokens != nil {
				outTokens = *chunk.OutputTokens
			}
			return nil
		})
		if err != nil && accumulated == "" {
			return nil, err
		}
		if err != nil {
			// A stream error after partial text must not be graded as a
			// completed answer.
			return nil, fmt.Errorf("stream error after partial output: %w", err)
		}
	}

	durationMs := time.Since(start).Seconds() * 1000.0
	costIn, costOut := inTokens, outTokens
	if costIn == 0 {
		costIn = 20
	}
	if costOut == 0 {
		costOut = 40
	}
	cost := adapter.EstimateCost(m.ModelID, costIn, costOut)

	var passed bool
	var proof string
	switch task.Protocol {
	case "humaneval":
		passed, proof = verifier.VerifyHumanEval(accumulated, task.TestCode)
	case "gsm8k":
		expected := toFloat(task.ExpectedAnswer)
		passed, proof = verifier.VerifyGSM8K(accumulated, expected)
	case "mmlu":
		expected := "A"
		if s, ok := task.ExpectedAnswer.(string); ok {
			expected = s
		}
		passed, proof = verifier.VerifyMMLU(accumulated, expected)
	case "ifeval":
		passed, proof = verifier.VerifyIFEval(accumulated, task.Rules)
	case "custom":
		expected := fmt.Sprintf("%v", task.ExpectedAnswer)
		passed = strings.Contains(normalizeAnswer(accumulated), normalizeAnswer(expected))
		proof = "Custom suite check (substring match on normalized answer)"
		if !passed {
			proof = fmt.Sprintf("Output does not contain expected answer %q", expected)
		}
	default:
		passed, proof = true, "Generic check passed"
	}
	if m.ProviderID == "mock" {
		proof = "SIMULATED (mock demo): " + proof
	}

	output := accumulated
	if len(output) > 800 {
		output = truncateUTF8(output, 800)
	}
	if outTokens == 0 {
		outTokens = 40
	}

	return &TaskResult{
		TaskID: task.ID, Title: task.Title, Protocol: task.Protocol,
		Passed: passed, Output: output, Proof: proof,
		DurationMs: roundN(durationMs, 2), OutputTokens: outTokens, Cost: cost,
	}, nil
}

func normalizeAnswer(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("$", "", ",", "", ".", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func toFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case string:
		var f float64
		fmt.Sscanf(n, "%f", &f)
		return f
	}
	return 0
}

func round1(v float64) float64 { return roundN(v, 1) }
func round2(v float64) float64 { return roundN(v, 2) }
func roundN(v float64, digits int) float64 {
	pow := 1.0
	for i := 0; i < digits; i++ {
		pow *= 10
	}
	return float64(int64(v*pow+0.5)) / pow
}

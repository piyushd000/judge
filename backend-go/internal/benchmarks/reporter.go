package benchmarks

import (
	"fmt"
	"html"
	"strings"
	"time"
)

// Reporter generates publication-ready HTML and Markdown benchmark reports.
type Reporter struct{}

func reportMeta(r *RunResult) (runID, dateStr, level, winner string) {
	runID = r.RunID
	if runID == "" {
		runID = "N/A"
	}
	dateStr = time.Now().UTC().Format("2006-01-02 15:04:05 UTC")
	level = strings.ToUpper(r.Level[:1]) + strings.ToLower(r.Level[1:])
	winner = r.WinnerModel
	if winner == "" {
		winner = "Unknown"
	}
	return
}

func rankBadge(i int) string {
	switch i {
	case 0:
		return "🥇 1st"
	case 1:
		return "🥈 2nd"
	case 2:
		return "🥉 3rd"
	}
	return fmt.Sprintf("#%d", i+1)
}

// GenerateHTMLReport builds the standalone dark-themed dashboard.
func (Reporter) GenerateHTMLReport(r *RunResult) string {
	runID, dateStr, level, winner := reportMeta(r)
	totalTasks := r.TotalTasks
	elapsed := r.TotalElapsedSec

	var rows strings.Builder
	for idx, rk := range r.Rankings {
		color := "#e4e4e7"
		if idx == 0 {
			color = "#eab308"
		}
		rows.WriteString(fmt.Sprintf(`
		<tr style="border-bottom: 1px solid #232734;">
			<td style="padding: 12px; font-weight: bold; color: %s;">%s</td>
			<td style="padding: 12px; font-weight: 600; color: #fff;">
				<span style="font-size: 10px; color: #a1a1aa; text-transform: uppercase; display: block;">%s</span>
				%s
			</td>
			<td style="padding: 12px; font-weight: bold; color: #6366f1; font-size: 14px;">%.1f%%</td>
			<td style="padding: 12px; color: #34d399;">%.1f%%</td>
			<td style="padding: 12px; color: #38bdf8;">%.1f%%</td>
			<td style="padding: 12px; color: #f472b6;">%.1f%%</td>
			<td style="padding: 12px; color: #fbbf24;">%.1f%%</td>
			<td style="padding: 12px; font-family: monospace; color: #cbd5e1;">%.1f tok/s</td>
			<td style="padding: 12px; font-family: monospace; color: #a1a1aa;">%.2fs</td>
			<td style="padding: 12px; font-family: monospace; color: #34d399;">$%.4f</td>
		</tr>`,
			color, rankBadge(idx), html.EscapeString(rk.ProviderID), html.EscapeString(rk.ModelID),
			rk.OverallScore, rk.DomainScores["humaneval"], rk.DomainScores["gsm8k"],
			rk.DomainScores["mmlu"], rk.DomainScores["ifeval"],
			rk.SpeedTokensPerSec, rk.TotalDurationSec, rk.TotalCost))
	}

	proofs := &strings.Builder{}
	if len(r.Rankings) > 0 {
		primary := r.Rankings[0]
		fmt.Fprintf(proofs, "<h3 style='margin-top: 32px; color: #f4f4f5;'>Verification Proof Traces (%s)</h3>", html.EscapeString(primary.DisplayName))
		for _, t := range primary.TaskResults {
			statusColor, statusLabel := "#22c55e", "PASS"
			if !t.Passed {
				statusColor, statusLabel = "#ef4444", "FAIL"
			}
			fmt.Fprintf(proofs, `
			<div style="background: #11141e; border: 1px solid #232734; border-radius: 8px; margin-bottom: 12px; padding: 14px;">
				<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
					<span style="font-weight: 600; font-size: 13px; color: #f4f4f5;">%s</span>
					<span style="background: %s22; color: %s; border: 1px solid %s66; padding: 2px 8px; border-radius: 4px; font-size: 11px; font-weight: bold; font-family: monospace;">%s</span>
				</div>
				<div style="font-size: 11px; color: #a1a1aa; font-family: monospace; margin-bottom: 8px;">
					Protocol: %s • Latency: %.2fms • Proof: %s
				</div>
				<pre style="background: #090b10; border: 1px solid #1c1f2b; border-radius: 6px; padding: 10px; font-size: 11px; color: #e2e8f0; overflow-x: auto; white-space: pre-wrap; font-family: monospace; margin: 0;">%s</pre>
			</div>`,
				html.EscapeString(t.Title), statusColor, statusColor, statusColor, statusLabel,
				strings.ToUpper(t.Protocol), t.DurationMs, html.EscapeString(t.Proof),
				html.EscapeString(t.Output))
		}
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>JUDGE AI Benchmark Report — %s</title>	<style>
		body {
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
			background-color: #08090d;
			color: #e4e4e7;
			margin: 0;
			padding: 32px 20px;
		}
		.container { max-width: 1040px; margin: 0 auto; }
		.header { border-bottom: 1px solid #27272a; padding-bottom: 24px; margin-bottom: 24px; }
		.badge {
			display: inline-block; background: #6366f120; color: #818cf8;
			border: 1px solid #6366f140; padding: 4px 10px; border-radius: 6px;
			font-size: 12px; font-family: monospace; font-weight: 600;
		}
		table {
			width: 100%%; border-collapse: collapse; background: #0e111a;
			border-radius: 8px; overflow: hidden; border: 1px solid #232734;
		}
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<span class="badge">JUDGE BENCHMARK PROTOCOL</span>
			<h1 style="font-size: 26px; color: #fff; margin: 12px 0 6px 0;">Official AI Model Benchmark &amp; Evaluation Report</h1>
			<p style="color: #a1a1aa; font-size: 13px; margin: 0;">
				Run ID: <code style="color: #818cf8;">%s</code> • Level: <strong>%s</strong> • Protocols: HumanEval, GSM8K, MMLU, IFEval • Total Tasks: %d • Date: %s
			</p>
		</div>

		<div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; margin-bottom: 28px;">
			<div style="background: #11141e; border: 1px solid #232734; padding: 18px; border-radius: 8px;">
				<span style="font-size: 11px; text-transform: uppercase; color: #a1a1aa; font-family: monospace;">Overall Winner</span>
				<div style="font-size: 20px; font-weight: bold; color: #eab308; margin-top: 4px;">🏆 %s</div>
			</div>
			<div style="background: #11141e; border: 1px solid #232734; padding: 18px; border-radius: 8px;">
				<span style="font-size: 11px; text-transform: uppercase; color: #a1a1aa; font-family: monospace;">Execution Time</span>
				<div style="font-size: 20px; font-weight: bold; color: #fff; margin-top: 4px;">%.2fs</div>
			</div>
			<div style="background: #11141e; border: 1px solid #232734; padding: 18px; border-radius: 8px;">
				<span style="font-size: 11px; text-transform: uppercase; color: #a1a1aa; font-family: monospace;">Models Evaluated</span>
				<div style="font-size: 20px; font-weight: bold; color: #fff; margin-top: 4px;">%d Models</div>
			</div>
		</div>

		<h2 style="font-size: 18px; color: #f4f4f5; margin-bottom: 14px;">Protocol Leaderboard &amp; Score Breakdown</h2>
		<table>
			<thead>
				<tr style="background: #161a26; color: #a1a1aa; text-align: left; font-size: 11px; text-transform: uppercase; font-family: monospace;">
					<th style="padding: 10px 12px;">Rank</th>
					<th style="padding: 10px 12px;">Model</th>
					<th style="padding: 10px 12px;">Composite</th>
					<th style="padding: 10px 12px;">HumanEval</th>
					<th style="padding: 10px 12px;">GSM8K</th>
					<th style="padding: 10px 12px;">MMLU</th>
					<th style="padding: 10px 12px;">IFEval</th>
					<th style="padding: 10px 12px;">Speed</th>
					<th style="padding: 10px 12px;">Latency</th>
					<th style="padding: 10px 12px;">Cost</th>
				</tr>
			</thead>
			<tbody style="font-size: 12px;">
				%s
			</tbody>
		</table>

		%s

		<div style="margin-top: 48px; border-top: 1px solid #27272a; padding-top: 16px; font-size: 11px; color: #71717a; text-align: center; font-family: monospace;">
			Generated deterministically by Judge Open-Source AI Benchmark Suite • MPL-2.0 License • https://github.com/piyushd000/judge
		</div>
	</div>
</body>
</html>`,
		html.EscapeString(runID[:min(8, len(runID))]), html.EscapeString(runID),
		html.EscapeString(level), totalTasks, dateStr,
		html.EscapeString(winner), elapsed, len(r.Rankings),
		rows.String(), proofs.String())
}

// GenerateMarkdownReport builds the GitHub-flavored Markdown summary.
func (Reporter) GenerateMarkdownReport(r *RunResult) string {
	runID, dateStr, level, winner := reportMeta(r)
	var md strings.Builder

	fmt.Fprintf(&md, "# JUDGE AI Benchmark Report\n\n")
	fmt.Fprintf(&md, "**Run ID:** `%s`  \n", runID)
	fmt.Fprintf(&md, "**Benchmark Level:** %s  \n", level)
	fmt.Fprintf(&md, "**Protocols:** HumanEval (Code), GSM8K (Math), MMLU (Knowledge), IFEval (Constraints)  \n")
	fmt.Fprintf(&md, "**Total Standardized Tasks:** %d  \n", r.TotalTasks)
	fmt.Fprintf(&md, "**Winner:** 🏆 **%s**  \n", winner)
	fmt.Fprintf(&md, "**Timestamp:** %s  \n\n", dateStr)

	md.WriteString("## Methodology & Scoring Logic\n\n")
	md.WriteString("1. **Execution**: Every model is evaluated concurrently on the same standardized task suite (`Quick`, `Standard`, or `Frontier`).\n")
	md.WriteString("2. **Deterministic Verifiers**:\n")
	md.WriteString("   - **HumanEval (Code)**: Executes generated code against unit-test assertions (`Pass@1`).\n")
	md.WriteString("   - **GSM8K (Math)**: Extracts final numeric answer and checks exact match.\n")
	md.WriteString("   - **MMLU (Knowledge)**: Validates multiple-choice answer key.\n")
	md.WriteString("   - **IFEval (Constraints)**: Verifies structural/formatting constraints.\n")
	md.WriteString("3. **Composite Score & Ranking**: `Composite = (PassedCount / TotalCount) * 100`. Ties are broken by throughput (`tok/s`) and total cost (`USD`).\n\n")

	md.WriteString("## Leaderboard & Domain Score Breakdown\n\n")
	md.WriteString("| Rank | Model | Composite | HumanEval (Pass@1) | GSM8K (Math) | MMLU (Knowledge) | IFEval (Constraints) | Speed (tok/s) | Total Cost |\n")
	md.WriteString("| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |\n")

	for idx, rk := range r.Rankings {
		modelCell := strings.ReplaceAll(rk.ModelID, "|", "\\|")
		providerCell := strings.ReplaceAll(rk.ProviderID, "|", "\\|")
		fmt.Fprintf(&md, "| %s | **%s** (%s) | **%.1f%%** | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f | $%.4f |\n",
			rankBadge(idx), modelCell, providerCell, rk.OverallScore,
			rk.DomainScores["humaneval"], rk.DomainScores["gsm8k"],
			rk.DomainScores["mmlu"], rk.DomainScores["ifeval"],
			rk.SpeedTokensPerSec, rk.TotalCost)
	}

	md.WriteString("\n---\n\n## Verification Proof Samples\n\n")
	if len(r.Rankings) > 0 {
		for _, t := range r.Rankings[0].TaskResults {
			badge := "✅ PASS"
			if !t.Passed {
				badge = "❌ FAIL"
			}
			fmt.Fprintf(&md, "### %s %s\n", badge, t.Title)
			fmt.Fprintf(&md, "- **Protocol:** %s\n", strings.ToUpper(t.Protocol))
			fmt.Fprintf(&md, "- **Verification Proof:** `%s`\n", strings.ReplaceAll(t.Proof, "`", "'"))
			fmt.Fprintf(&md, "- **Duration:** %.2fms\n\n", t.DurationMs)
			fmt.Fprintf(&md, "~~~\n%s\n~~~\n\n", t.Output)
		}
	}

	md.WriteString("\n*Generated by [Judge AI Benchmark Harness](https://github.com/piyushd000/judge). MPL-2.0 License.*\n")
	return md.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

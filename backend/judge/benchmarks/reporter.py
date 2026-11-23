import json
from datetime import datetime
from typing import Dict, Any

class BenchmarkReporter:
    """Generates publication-ready HTML and Markdown benchmark evaluation reports."""

    @staticmethod
    def generate_html_report(data: Dict[str, Any]) -> str:
        run_id = data.get("run_id", "N/A")
        date_str = datetime.now().strftime("%Y-%m-%d %H:%M:%S UTC")
        level = data.get("level", "quick").capitalize()
        winner = data.get("winner_model", "Unknown")
        rankings = data.get("rankings", [])
        total_tasks = data.get("total_tasks", 0)
        elapsed_sec = data.get("total_elapsed_sec", 0)

        # Build ranking table rows
        rows_html = ""
        for idx, r in enumerate(rankings):
            rank_badge = "🥇 1st" if idx == 0 else ("🥈 2nd" if idx == 1 else ("🥉 3rd" if idx == 2 else f"#{idx+1}"))
            d_scores = r.get("domain_scores", {})
            rows_html += f"""
            <tr style="border-bottom: 1px solid #232734;">
                <td style="padding: 12px; font-weight: bold; color: {'#eab308' if idx == 0 else '#e4e4e7'};">{rank_badge}</td>
                <td style="padding: 12px; font-weight: 600; color: #fff;">
                    <span style="font-size: 10px; color: #a1a1aa; text-transform: uppercase; display: block;">{r.get('provider_id')}</span>
                    {r.get('model_id')}
                </td>
                <td style="padding: 12px; font-weight: bold; color: #6366f1; font-size: 14px;">{r.get('overall_score')}%</td>
                <td style="padding: 12px; color: #34d399;">{d_scores.get('humaneval', 0)}%</td>
                <td style="padding: 12px; color: #38bdf8;">{d_scores.get('gsm8k', 0)}%</td>
                <td style="padding: 12px; color: #f472b6;">{d_scores.get('mmlu', 0)}%</td>
                <td style="padding: 12px; color: #fbbf24;">{d_scores.get('ifeval', 0)}%</td>
                <td style="padding: 12px; font-family: monospace; color: #cbd5e1;">{r.get('speed_tokens_per_sec')} tok/s</td>
                <td style="padding: 12px; font-family: monospace; color: #a1a1aa;">{r.get('total_duration_sec')}s</td>
                <td style="padding: 12px; font-family: monospace; color: #34d399;">${r.get('total_cost'):.4f}</td>
            </tr>
            """

        # Build task proof sections
        proof_sections = ""
        if rankings:
            primary_model = rankings[0]
            proof_sections += f"<h3 style='margin-top: 32px; color: #f4f4f5;'>Verification Proof Traces ({primary_model.get('display_name')})</h3>"
            for t_res in primary_model.get("task_results", []):
                status_color = "#22c55e" if t_res.get("passed") else "#ef4444"
                status_label = "PASS" if t_res.get("passed") else "FAIL"
                proof_sections += f"""
                <div style="background: #11141e; border: 1px solid #232734; border-radius: 8px; margin-bottom: 12px; padding: 14px;">
                    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
                        <span style="font-weight: 600; font-size: 13px; color: #f4f4f5;">{t_res.get('title')}</span>
                        <span style="background: {status_color}22; color: {status_color}; border: 1px solid {status_color}66; padding: 2px 8px; border-radius: 4px; font-size: 11px; font-weight: bold; font-family: monospace;">{status_label}</span>
                    </div>
                    <div style="font-size: 11px; color: #a1a1aa; font-family: monospace; margin-bottom: 8px;">
                        Protocol: {t_res.get('protocol').upper()} • Latency: {t_res.get('duration_ms')}ms • Proof: {t_res.get('proof')}
                    </div>
                    <pre style="background: #090b10; border: 1px solid #1c1f2b; border-radius: 6px; padding: 10px; font-size: 11px; color: #e2e8f0; overflow-x: auto; white-space: pre-wrap; font-family: monospace; margin: 0;">{t_res.get('output')}</pre>
                </div>
                """

        html = f"""<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>JUDGE AI Benchmark Report — {run_id[:8]}</title>
    <style>
        body {{
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
            background-color: #08090d;
            color: #e4e4e7;
            margin: 0;
            padding: 32px 20px;
        }}
        .container {{
            max-width: 1040px;
            margin: 0 auto;
        }}
        .header {{
            border-bottom: 1px solid #27272a;
            padding-bottom: 24px;
            margin-bottom: 24px;
        }}
        .badge {{
            display: inline-block;
            background: #6366f120;
            color: #818cf8;
            border: 1px solid #6366f140;
            padding: 4px 10px;
            border-radius: 6px;
            font-size: 12px;
            font-family: monospace;
            font-weight: 600;
        }}
        table {{
            width: 100%;
            border-collapse: collapse;
            background: #0e111a;
            border-radius: 8px;
            overflow: hidden;
            border: 1px solid #232734;
        }}
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <span class="badge">JUDGE BENCHMARK PROTOCOL</span>
            <h1 style="font-size: 26px; color: #fff; margin: 12px 0 6px 0;">Official AI Model Benchmark & Evaluation Report</h1>
            <p style="color: #a1a1aa; font-size: 13px; margin: 0;">
                Run ID: <code style="color: #818cf8;">{run_id}</code> • Level: <strong>{level}</strong> • Protocols: HumanEval, GSM8K, MMLU, IFEval • Total Tasks: {total_tasks} • Date: {date_str}
            </p>
        </div>

        <div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; margin-bottom: 28px;">
            <div style="background: #11141e; border: 1px solid #232734; padding: 18px; border-radius: 8px;">
                <span style="font-size: 11px; text-transform: uppercase; color: #a1a1aa; font-family: monospace;">Overall Winner</span>
                <div style="font-size: 20px; font-weight: bold; color: #eab308; margin-top: 4px;">🏆 {winner}</div>
            </div>
            <div style="background: #11141e; border: 1px solid #232734; padding: 18px; border-radius: 8px;">
                <span style="font-size: 11px; text-transform: uppercase; color: #a1a1aa; font-family: monospace;">Execution Time</span>
                <div style="font-size: 20px; font-weight: bold; color: #fff; margin-top: 4px;">{elapsed_sec}s</div>
            </div>
            <div style="background: #11141e; border: 1px solid #232734; padding: 18px; border-radius: 8px;">
                <span style="font-size: 11px; text-transform: uppercase; color: #a1a1aa; font-family: monospace;">Models Evaluated</span>
                <div style="font-size: 20px; font-weight: bold; color: #fff; margin-top: 4px;">{len(rankings)} Models</div>
            </div>
        </div>

        <h2 style="font-size: 18px; color: #f4f4f5; margin-bottom: 14px;">Protocol Leaderboard & Score Breakdown</h2>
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
                {rows_html}
            </tbody>
        </table>

        {proof_sections}

        <div style="margin-top: 48px; border-top: 1px solid #27272a; padding-top: 16px; font-size: 11px; color: #71717a; text-align: center; font-family: monospace;">
            Generated deterministically by Judge Open-Source AI Benchmark Suite • MPL-2.0 License • https://github.com/piyushd000/judge
        </div>
    </div>
</body>
</html>
"""
        return html

    @staticmethod
    def generate_markdown_report(data: Dict[str, Any]) -> str:
        run_id = data.get("run_id", "N/A")
        date_str = datetime.now().strftime("%Y-%m-%d %H:%M:%S UTC")
        level = data.get("level", "quick").capitalize()
        winner = data.get("winner_model", "Unknown")
        rankings = data.get("rankings", [])
        total_tasks = data.get("total_tasks", 0)

        md = f"# JUDGE AI Benchmark Report\n\n"
        md += f"**Run ID:** `{run_id}`  \n"
        md += f"**Benchmark Level:** {level}  \n"
        md += f"**Protocols:** HumanEval (Code), GSM8K (Math), MMLU (Knowledge), IFEval (Constraints)  \n"
        md += f"**Total Standardized Tasks:** {total_tasks}  \n"
        md += f"**Winner:** 🏆 **{winner}**  \n"
        md += f"**Timestamp:** {date_str}  \n\n"

        md += "## Leaderboard & Domain Score Breakdown\n\n"
        md += "| Rank | Model | Composite | HumanEval (Pass@1) | GSM8K (Math) | MMLU (Knowledge) | IFEval (Constraints) | Speed (tok/s) | Total Cost |\n"
        md += "| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |\n"

        for idx, r in enumerate(rankings):
            rank_str = f"🥇 1st" if idx == 0 else (f"🥈 2nd" if idx == 1 else (f"🥉 3rd" if idx == 2 else f"#{idx+1}"))
            d = r.get("domain_scores", {})
            md += f"| {rank_str} | **{r.get('model_id')}** ({r.get('provider_id')}) | **{r.get('overall_score')}%** | {d.get('humaneval', 0)}% | {d.get('gsm8k', 0)}% | {d.get('mmlu', 0)}% | {d.get('ifeval', 0)}% | {r.get('speed_tokens_per_sec')} | ${r.get('total_cost'):.4f} |\n"

        md += "\n---\n\n## Verification Proof Samples\n\n"
        if rankings:
            for t in rankings[0].get("task_results", []):
                badge = "✅ PASS" if t.get("passed") else "❌ FAIL"
                md += f"### {badge} {t.get('title')}\n"
                md += f"- **Protocol:** {t.get('protocol').upper()}\n"
                md += f"- **Verification Proof:** `{t.get('proof')}`\n"
                md += f"- **Duration:** {t.get('duration_ms')}ms\n\n"
                md += f"```\n{t.get('output')}\n```\n\n"

        md += "\n*Generated by [Judge AI Benchmark Harness](https://github.com/piyushd000/judge). MPL-2.0 License.*\n"
        return md

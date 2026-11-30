# JUDGE — The Authoritative AI Benchmark & Multi-Model Evaluation Harness

[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-blue.svg)](https://opensource.org/licenses/MPL-2.0)
[![Go 1.27+](https://img.shields.io/badge/backend-Go_1.27%2B-00ADD8.svg)](https://go.dev/)
[![React 19](https://img.shields.io/badge/frontend-React_19_%7C_Tailwind_v4-indigo.svg)](https://react.dev/)
[![Zero Cloud Lock-in](https://img.shields.io/badge/privacy-100%25_Local_&_Encrypted-success.svg)](https://github.com/piyushd000/judge)

> **"One task. Multiple models. Simultaneous execution. Deterministic proof. Objective comparison."**

**Judge** is an open-source, cross-platform AI model evaluation and benchmarking harness. Unlike conventional chatbots that force users into sequential, isolated interactions, Judge is designed from the ground up for **simultaneous parallel execution** and **objective, verifiable benchmarking** across frontier AI models and autonomous agents.

Whether you are comparing **Claude 3.5 Sonnet vs. GPT-4o vs. Gemini 2.0 Flash**, evaluating local models running on **Ollama / vLLM**, or benchmarking coding and mathematical capabilities across your fine-tuned models, Judge provides an uncompromising, publication-grade evaluation lab on your desktop.

---

## Table of Contents

- [Why Judge?](#why-judge)
- [Key Features](#key-features)
- [The Benchmark Suite](#the-benchmark-suite)
  - [Supported Protocols](#supported-protocols)
  - [Effort & Intelligence Tiers](#effort--intelligence-tiers)
  - [Verifiable Proof Engine](#verifiable-proof-engine)
  - [Publication-Ready Reports](#publication-ready-reports)
- [Harness Design & Interface](#harness-design--interface)
- [Dual Execution Modes](#dual-execution-modes)
- [Supported Providers](#supported-providers)
- [Architecture](#architecture)
- [Quickstart Guide](#quickstart-guide)
- [Automated Testing](#automated-testing)
- [API Reference](#api-reference)
- [Security & Local-First Architecture](#security--local-first-architecture)
- [License](#license)

---

## Why Judge?

Traditional AI benchmarks suffer from two core problems:
1. **Opaque & Unverifiable Metrics**: Public leaderboards publish aggregate scores without reproducible proof traces, sandboxed test execution logs, or cost/latency disclosures.
2. **Tedious Manual Testing**: Developers, researchers, and enterprises testing multiple models for production workflows are forced to copy-paste prompts into multiple browser tabs, manually timing responses and guessing token costs.

Judge replaces that friction with a unified, local-first evaluation environment:
- **Instant Parallel Execution**: Dispatch one prompt across 3+ models simultaneously over real-time Server-Sent Events (SSE).
- **Zero Hallucinated Scores**: Every benchmark task runs through strict, programmatic Python unit tests or mathematical regex verifiers.
- **Publication-Grade Proof**: Export standalone dark-themed HTML dashboards and GitHub-flavored Markdown reports with complete execution traces in one click.

---

## Key Features

- ⚡ **One-Click AI Benchmark Suite**: Industry-standard **MMLU**, **HumanEval**, **GSM8K**, and **IFEval** protocols with deterministic verification.
- 📐 **Minimalist High-Density UI**: Clean OpenCode-style interface featuring 3 equal vertical columns, subtle dividing lines, live latency/cost header tags, and a centered bottom prompt composer.
- 🧪 **Deterministic Proof Verification**: Functional Python code execution in isolated subprocess sandboxes; mathematical canonical expression parsing; MMLU multi-choice extraction; IFEval rule compliance.
- 📊 **Publication-Ready Export**: Instantly download standalone, self-contained HTML benchmark reports and Markdown summaries for technical papers or stakeholder presentations.
- 🤖 **Dual Execution Modes**:
  - **Mode A (Model Mode)**: Direct streaming chat via provider APIs.
  - **Mode B (Agent Mode)**: Autonomous ReAct loops with tool calling (`read_file`, `write_file`, `edit_file`, `execute_command`) and strict path-confinement sandboxes.
- 🔑 **Universal Provider Independence**: Native adapters for **OpenAI**, **Anthropic**, **Google Gemini**, **OpenRouter**, **Local OpenAI Compatible** (Ollama, vLLM, LM Studio), and an offline zero-cost simulator.
- 🔒 **Encrypted Credential Security**: API keys are encrypted with AES-256 Fernet keys before local persistence.
- 💾 **Local-First SQLite Database**: All sessions, execution telemetry, logs, and benchmark leaderboards remain 100% on your local machine (`data/judge.db`).

---

## The Benchmark Suite

Judge incorporates a rigorous, standardized evaluation engine designed to measure frontier intelligence, reasoning rigor, code synthesis accuracy, and constraint compliance.

```
+-------------------------------------------------------------------------+
|                         JUDGE BENCHMARK SUITE                           |
|                                                                         |
|  [ Quick Smoke Test: 4 Tasks ] [ Standard: 8 Tasks ] [ Frontier: 16 ]   |
|                                                                         |
|  Targets:  [OpenAI: GPT-4o]  [Anthropic: Claude 3.5]  [Google: Gemini]  |
|                                                                         |
|                          [ RUN BENCHMARK ]                              |
+-------------------------------------------------------------------------+
                                    │
       ┌────────────────────────────┼────────────────────────────┐
       ▼                            ▼                            ▼
  [HumanEval]                   [GSM8K]                   [MMLU & IFEval]
  Python AST & Unit Tests    Multi-Step Math           Knowledge & Constraints
  Pass@1 Subprocess Exec     Regex Canonical Match     Deterministic Option Extraction
       │                            │                            │
       └────────────────────────────┼────────────────────────────┘
                                    ▼
                         [ VERIFIABLE LEADERBOARD ]
                     Composite % • tok/s • Cost • Proof
                                    │
                     ┌──────────────┴──────────────┐
                     ▼                             ▼
            [ Download HTML ]             [ Export Markdown ]
            Standalone Dashboard          Publication Summary
```

### Supported Protocols

1. **HumanEval (Code Generation & Algorithmic Synthesis)**
   - Tests functional Python programming capabilities.
   - Model code output is extracted via AST/markdown regex and executed against standardized test suites inside a sandboxed subprocess with strict timeouts.
   - Evaluates pure **Pass@1** correctness.

2. **GSM8K (Multi-Step Mathematical Reasoning)**
   - Tests grade-school and competition math reasoning.
   - Prompts enforce step-by-step reasoning ending with `#### <number>`.
   - The verifier extracts and normalizes the canonical final numeric answer (accounting for commas, decimals, and negative signs).

3. **MMLU (Massive Multitask Language Understanding)**
   - Standard multiple-choice knowledge evaluation across STEM, Humanities, and Social Sciences.
   - Tests factual accuracy and reasoning without ambiguity.
   - Verifier extracts predicted option letters (`A`, `B`, `C`, `D`) from natural language explanations.

4. **IFEval (Instruction-Following Evaluation)**
   - Evaluates strict compliance with verifiable formatting and negative constraints:
     - Exact word count brackets (e.g. *between 80 and 120 words*).
     - Forbidden word rules (e.g. *do not use the letter 'e'* or *forbidden vocabulary*).
     - Structural constraints (e.g. *valid JSON format only*, *numbered lists*).
     - Casing rules (e.g. *entire response must be UPPERCASE*).

### Effort & Intelligence Tiers

Select how deep you want the benchmark to run with a single click:
- ⚡ **Quick Smoke Test (4 tasks, ~30-60s)**: 1 curated task per protocol. Rapid verification of model latency, basic reasoning, and coding correctness.
- ⚖️ **Standard Benchmark (8 tasks, ~2-3 mins)**: 2 tasks per protocol. Statistically sound evaluation balanced for speed and accuracy.
- 🧠 **Frontier Stress Test (16 tasks, ~5-8 mins)**: Full evaluation suite covering high-complexity algorithms, multi-step math logic, and strict multi-constraint instruction following.

### Verifiable Proof Engine

Judge eliminates subjective scoring. Every task outcome is classified as `PASS` or `FAIL` backed by concrete proof strings:
- Unit test execution results: `All 3 assertions passed in subprocess`
- Math verification: `Extracted: 48, Expected: 48 (Exact match)`
- MMLU verification: `Matched predicted (C) with ground truth (C)`
- IFEval constraints: `Word count: 96 (within 80-120); No forbidden words found`

### Publication-Ready Reports

Export professional artifacts to showcase evaluation results:
- **Standalone Dark-Themed HTML Dashboard**: Self-contained single-file HTML featuring podium rankings, composite percentage bars, per-domain radar breakdowns, cost/speed telemetry, and collapsible task execution traces.
- **GitHub-Flavored Markdown Report**: Ready to commit directly to your GitHub repository or include in engineering documentation.

---

## Harness Design & Interface

The user interface follows a modern, distraction-free **OpenCode aesthetic**:

1. **Top Bar**: Minimalist header with the `JUDGE` identifier, active task summary, `⚡ Benchmark` trigger button, and `Compare` analysis button.
2. **Three-Column Parallel Grid**: 
   - Screen cleanly divided into 3 vertical columns separated by two subtle borders (`divide-zinc-800`).
   - Column headers display the active model name, a live status beacon, elapsed execution time (e.g. `1.59s`), and exact API cost (e.g. `$0.0001`) directly beside the selector.
   - Includes quick inspect (`↗`) and column retry (`↻`) controls.
3. **Centered Floating Prompt Box**:
   - Anchored at the bottom center of the screen with subtle backdrop blur.
   - Auto-expanding multiline textarea with `Enter` (submit) and `Shift+Enter` (newline).
   - Mode selector pill (`Model` vs `Agent`) and attachment chips.
4. **Minimal Slide-out Drawer**:
   - Accessible via the top-left `[≡]` icon.
   - Searchable session history with full recall.
   - Deep provider settings: API keys, base URLs (preset buttons for Ollama `localhost:11434`, LM Studio `localhost:1234`, vLLM), temperature sliders, max tokens, and real-time connectivity testing.

---

## Dual Execution Modes

### Mode A — Model Mode
Direct parallel interaction through official provider streaming APIs. Ideal for comparing output tone, creativity, formatting, latency, and raw response quality.

### Mode B — Agent Mode
Autonomous execution harness where each model operates as an independent agent:
- **ReAct Execution Loop**: Models generate Thoughts, Actions, and Action Inputs.
- **Tool Calling Suite**:
  - `read_file(path)`
  - `write_file(path, content)`
  - `edit_file(path, target, replacement)`
  - `execute_command(command)`
- **Confinement Sandbox**: Every agent runs inside a dedicated workspace directory (`workspaces/{session_id}/{model_name}`). Path traversal attacks (`../`) are strictly blocked, and commands execute under isolated subprocesses with real-time logging.

---

## Supported Providers

| Provider | Supported Models | Streaming | Mode A | Mode B | Custom Endpoint |
|---|---|:---:|:---:|:---:|:---:|
| **OpenAI** | GPT-4o, o1, o3-mini, GPT-4-turbo | ✅ | ✅ | ✅ | ✅ |
| **Anthropic** | Claude 3.5 Sonnet, Claude 3.5 Haiku, Opus | ✅ | ✅ | ✅ | ✅ |
| **Google Gemini** | Gemini 2.0 Flash, Gemini 1.5 Pro, Flash Thinking | ✅ | ✅ | ✅ | ✅ |
| **OpenRouter** | DeepSeek R1, Llama 3.3 70B, Qwen 2.5, Mistral | ✅ | ✅ | ✅ | ✅ |
| **Local / Custom** | Ollama, vLLM, LM Studio, LocalAI | ✅ | ✅ | ✅ | ✅ |
| **Judge Mock Simulator** | Fast (70 tok/s), Reasoner (20 tok/s), Coder | ✅ | ✅ | ✅ | N/A |

---

## Architecture

```
judge/
├── backend-go/                  # Go 1.27 backend (single static binary, zero runtime deps)
│   ├── main.go                  # HTTP wiring, CORS, routes
│   └── internal/
│       ├── api/                 # REST & SSE handlers (sessions, providers, benchmark, ...)
│       ├── benchmarks/          # Industry benchmark engine
│       │   ├── protocols.go     # HumanEval, GSM8K, MMLU, IFEval curated tasks
│       │   ├── verifiers.go     # Deterministic regex + subprocess verifiers
│       │   ├── runner.go        # Multi-model parallel benchmark executor
│       │   └── reporter.go      # Standalone HTML dashboard & Markdown generator
│       ├── execution/           # Parallel orchestrator & per-column streaming runner
│       ├── providers/           # Multi-provider streaming adapters
│       ├── agents/              # Mode B ReAct loop, tools, and sandboxing
│       ├── db/                  # Local SQLite persistence (schema-compatible)
│       ├── evaluation/          # Metrics comparator, automated checks, AI judge
│       ├── events/              # SSE event model
│       ├── keystore/            # Fernet-compatible AES-256 encrypted credential vault
│       ├── models/              # API schemas (snake_case contract)
│       └── config/              # Paths & runtime configuration
│
├── frontend/                    # React 19 + TypeScript + Tailwind CSS UI
│   ├── src/
│   │   ├── components/
│   │   │   ├── benchmark/     # One-click Benchmark modal, podium, and traces
│   │   │   ├── columns/       # 3-column split view with live metrics
│   │   │   ├── composer/      # Floating centered bottom prompt composer
│   │   │   ├── nav/           # Top bar and slide-out settings drawer
│   │   │   └── inspector/     # Full-screen single-model deep inspection view
│   │   ├── services/          # Typed API client
│   │   └── types/             # Shared TypeScript schemas
│
├── legacy/                      # Original Python (FastAPI) backend, kept for reference
├── scripts/                     # Dev, build, and packaging scripts
└── README.md
```

---

## Quickstart Guide

### 1. Prerequisites
- **Go 1.27+**
- **Node.js 18+** and `npm`
- `python3` on PATH (only used to sandbox-execute HumanEval unit tests)

### 2. Installation
```bash
# Clone the repository
git clone https://github.com/piyushd000/judge.git
cd judge

# Build the Go backend (single ~18 MB static binary, no venv / no pip)
cd backend-go && go build -o judge . && cd ..

# Install frontend dependencies
cd frontend && npm install && cd ..
```

### 3. Launch Development Server
```bash
# Launch both the Go backend (port 8000) and Vite frontend (port 5173)
./scripts/dev.sh
# or
python3 run.py
```

Navigate to **http://localhost:5173** in your browser.

---

## Automated Testing

```bash
# Backend: vet + build (static binary, no runtime dependencies)
cd backend-go && go vet ./... && go build -o judge . 

# Frontend production build & type checks
cd frontend && npm run build
```

---

## API Reference

### Benchmark Endpoints

- `POST /api/benchmark/run`
  - Dispatches an asynchronous multi-model benchmark run.
  - Body:
    ```json
    {
      "level": "quick", // "quick" | "standard" | "frontier"
      "models": [
        { "provider_id": "openai", "model_id": "gpt-4o", "column_index": 0 },
        { "provider_id": "anthropic", "model_id": "claude-3-5-sonnet-20241022", "column_index": 1 },
        { "provider_id": "gemini", "model_id": "gemini-2.0-flash", "column_index": 2 }
      ]
    }
    ```
- `GET /api/benchmark/{run_id}/export/html`
  - Returns a self-contained, publication-ready HTML dashboard file.
- `GET /api/benchmark/{run_id}/export/markdown`
  - Returns a structured GitHub-flavored Markdown evaluation report.

### Session & Execution Endpoints

- `POST /api/sessions` — Create a new parallel evaluation session.
- `GET /api/sessions/{id}/stream` — SSE endpoint streaming real-time tokens, status updates, tool outputs, and cost telemetry.
- `POST /api/sessions/{id}/cancel` — Abort all ongoing model executions.
- `GET /api/providers` — List all registered providers, configuration, and API key status.
- `POST /api/providers/{provider_id}/key` — Encrypt and save provider credentials and custom configuration.
- `POST /api/providers/{provider_id}/test` — Test provider network latency and model connectivity.

---

## Security & Local-First Architecture

1. **Zero External Data Exfiltration**: Evaluation prompts, benchmark results, agent transcripts, and model outputs are stored exclusively in your local SQLite database (`data/judge.db`).
2. **Encrypted Key Vault**: API keys are encrypted at rest using Fernet-compatible AES-256-CBC + HMAC-SHA256 (keys derived via PBKDF2-HMAC-SHA256); keystores written by the original Python backend remain readable.
3. **Sandboxed Command Execution**: Mode B agents execute commands within strictly confined directories. Attempts to traverse outside the workspace (`../../`) are blocked and logged.

---

## License

Judge is open-source software licensed under the **Mozilla Public License 2.0 (MPL-2.0)**. See the [LICENSE](LICENSE) file for details.

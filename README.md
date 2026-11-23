# JUDGE — Hybrid AI Model & Agent Evaluation Harness

> **One task. Multiple models. Parallel execution. Independent results. Objective comparison.**

Judge is an open-source, cross-platform desktop application designed for objective, simultaneous AI evaluation. Unlike conventional chatbots, Judge distributes a single shared task across multiple AI models or autonomous agent sandboxes concurrently, streaming their outputs into independent columns with real-time latency, token usage, and cost tracking.

---

## Key Features

- **Central Prompt Composer**: Submit rich instructions, code, or file attachments above independent model columns.
- **Dynamic Multi-Column Grid**: 3-column default layout with support for 2, 4, 5+ models with independent controls (stop, retry, expand).
- **Dual Execution Modes**:
  - **Mode A (Model Mode)**: Direct streaming chat via official provider APIs.
  - **Mode B (Agent Mode)**: Autonomous ReAct agent loops with isolated workspace directories, path traversal protection, tool calling (`read_file`, `write_file`, `edit_file`, `execute_command`), and shell sandboxing.
- **Provider Independence**: Adapters for **OpenAI**, **Anthropic**, **Google Gemini**, **OpenRouter**, and **Custom / Local OpenAI-compatible endpoints** (Ollama, vLLM, LM Studio).
- **Objective Evaluation Engine**:
  - Side-by-side synchronized comparison & visual text differences.
  - Performance metrics table (Speed in tok/s, Latency, Token counts, API Cost).
  - Human review (Winner selection, 5-star rating, comments).
  - Automated format validation (Python syntax AST, JSON parsing).
  - AI-assisted evaluation using an independent judge model with a standard rubric.
- **Local-First SQLite Persistence**: Complete session histories, metrics, and ratings stored locally in `data/judge.db`.
- **Encrypted Credential Security**: API keys are encrypted via OS Keyring / AES-256 vault before disk storage.
- **Offline / Mock Mode**: Zero-cost built-in simulator for testing and offline development.

---

## Architecture Overview

```
judge/
├── frontend/                  # React 19 + TypeScript + Tailwind CSS UI
│   ├── src/
│   │   ├── components/
│   │   │   ├── nav/           # Area A: Header, Status, History, Settings toggles
│   │   │   ├── composer/      # Area B: Shared Prompt Composer & Attachments
│   │   │   ├── columns/       # Area C: Dynamic Execution Columns & Controls
│   │   │   ├── inspector/     # Full-screen single-model detail view & logs
│   │   │   ├── comparison/    # Side-by-side comparison, metrics table, diffs
│   │   │   ├── history/       # Session history list, repeat, export
│   │   │   └── settings/      # Provider configuration & secure API keys
│   │   ├── services/          # REST & SSE API client
│   │   └── types/             # TypeScript schemas matching backend models
│
├── backend/                   # Python 3 Asyncio FastAPI backend
│   ├── judge/
│   │   ├── api/               # REST & SSE routes (sessions, providers, evaluation, history, attachments)
│   │   ├── execution/         # Parallel orchestrator, runner, event pipelines
│   │   ├── providers/         # Multi-provider adapter layer (OpenAI, Anthropic, Gemini, OpenRouter, Custom, Mock)
│   │   ├── agents/            # Mode B autonomous loop, tools, sandbox
│   │   ├── evaluation/        # Metrics, automated validators, AI judge
│   │   ├── db/                # SQLite local database service (aiosqlite)
│   │   └── security/          # Keyring / AES-256 encrypted credential store
│
├── src-tauri/                 # Tauri 2 cross-platform desktop shell
├── tests/                     # Backend and frontend automated tests
└── scripts/                   # Development and test runners
```

---

## Quickstart

### 1. Prerequisites
- **Python 3.10+** (with `uv` or `pip`)
- **Node.js 18+** and `npm`

### 2. Setup & Run
```bash
# Clone the repository
git clone https://github.com/piyushd000/judge.git
cd judge

# Install backend dependencies
uv venv .venv
source .venv/bin/activate
uv pip install -r requirements.txt

# Install frontend dependencies
cd frontend && npm install && cd ..

# Launch development environment (Frontend + Backend)
./scripts/dev.sh
# Or with python: python run.py
```

Open your browser at **http://localhost:5173**.

---

## Running Automated Tests

```bash
# Run backend pytest suite
PYTHONPATH=backend .venv/bin/pytest tests/backend/ -v

# Run frontend production build test
cd frontend && npm run build
```

---

## License

Judge is open-source software licensed under the **Mozilla Public License Version 2.0 (MPL-2.0)**. See [LICENSE](LICENSE) and [NOTICE](NOTICE) for details.

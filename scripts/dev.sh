#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

echo "=== Starting Judge Evaluation Engine ==="

# Check virtual environment
if [ ! -d ".venv" ]; then
    echo "Creating Python virtualenv..."
    uv venv .venv
    source .venv/bin/activate
    uv pip install -r requirements.txt || true
else
    source .venv/bin/activate
fi

# Ensure data directory exists
mkdir -p data/sessions data/attachments

# Start backend in background
echo "Starting FastAPI backend on http://127.0.0.1:8000..."
PYTHONPATH=backend python -m uvicorn judge.main:app --host 127.0.0.1 --port 8000 &
BACKEND_PID=$!

cleanup() {
    echo "Shutting down Judge..."
    kill $BACKEND_PID 2>/dev/null || true
    exit 0
}
trap cleanup SIGINT SIGTERM EXIT

# Start Vite frontend
echo "Starting React frontend on http://localhost:5173..."
cd frontend
npm run dev

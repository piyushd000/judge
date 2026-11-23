#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

echo "=== Starting Judge Evaluation Engine ==="

source .venv/bin/activate

# Ensure data directory exists
mkdir -p data/sessions data/attachments

# Start backend in background
echo "Starting FastAPI backend on http://127.0.0.1:8000..."
PYTHONPATH=backend python -m uvicorn judge.main:app --host 0.0.0.0 --port 8000 --reload --reload-dir backend/judge &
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
npm run dev -- --host 0.0.0.0 --port 5173

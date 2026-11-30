#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

echo "=== Starting Judge Evaluation Engine (Go backend) ==="

# Ensure data directory exists
mkdir -p data/sessions data/attachments

# Build Go backend if needed
BIN="backend-go/judge"
if [ ! -f "$BIN" ]; then
    echo "Building Go backend (first run)..."
    (cd backend-go && go build -o judge .)
fi

# Start Go backend in background
echo "Starting backend on http://127.0.0.1:8000..."
"$BIN" &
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

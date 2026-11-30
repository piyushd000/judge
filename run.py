"""Unified Python launcher for Judge (Go backend)."""
import subprocess
import sys
import os
import time
from pathlib import Path

ROOT = Path(__file__).parent.resolve()
BINARY = ROOT / "backend-go" / "judge"


def build_backend():
    if BINARY.exists():
        return
    print("[0/2] Building Go backend (first run) ...")
    subprocess.run(["go", "build", "-o", str(BINARY), "."], cwd=str(ROOT / "backend-go"), check=True)


def main():
    print("=" * 60)
    print("  JUDGE — AI Model & Agent Evaluation Harness (Go engine)")
    print("=" * 60)

    build_backend()

    env = os.environ.copy()

    # Start Go backend
    print("[1/2] Starting Go backend on http://127.0.0.1:8000 ...")
    backend_proc = subprocess.Popen([str(BINARY)], env=env, cwd=str(ROOT))

    time.sleep(1)

    # Start frontend
    print("[2/2] Starting frontend on http://localhost:5173 ...")
    try:
        frontend_proc = subprocess.Popen(
            ["npm", "run", "dev"],
            cwd=str(ROOT / "frontend")
        )
        frontend_proc.wait()
    except KeyboardInterrupt:
        print("\nShutting down Judge services...")
    finally:
        backend_proc.terminate()
        try:
            frontend_proc.terminate()
        except Exception:
            pass


if __name__ == "__main__":
    main()

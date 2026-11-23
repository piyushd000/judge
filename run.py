"""Unified Python launcher for Judge."""
import subprocess
import sys
import os
import time
from pathlib import Path

ROOT = Path(__file__).parent.resolve()
VENV_BIN = ROOT / ".venv" / "bin"
UVICORN = VENV_BIN / "uvicorn" if (VENV_BIN / "uvicorn").exists() else "uvicorn"

def main():
    print("=" * 60)
    print("  JUDGE — AI Model & Agent Evaluation Harness")
    print("=" * 60)

    env = os.environ.copy()
    env["PYTHONPATH"] = str(ROOT / "backend")

    # Start FastAPI backend
    print("[1/2] Starting backend on http://127.0.0.1:8000 ...")
    backend_proc = subprocess.Popen(
        [str(UVICORN), "judge.main:app", "--host", "127.0.0.1", "--port", "8000"],
        env=env,
        cwd=str(ROOT)
    )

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

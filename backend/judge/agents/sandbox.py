import os
import shutil
import asyncio
from pathlib import Path
from typing import Dict, Any, List, Optional
from judge.config import SESSIONS_DIR

DANGEROUS_COMMANDS = [
    "rm -rf /", "mkfs", "dd if=/dev/zero", ":(){ :|:& };:",
    "> /dev/sda", "chmod -R 777 /", "shutdown", "reboot"
]

class AgentSandbox:
    """Isolated directory structure and safe command execution environment for an agent."""

    def __init__(self, session_id: str, model_id: str):
        self.session_id = session_id
        safe_model_name = "".join(c if c.isalnum() or c in ("-", "_") else "_" for c in model_id)
        self.base_dir = SESSIONS_DIR / session_id / safe_model_name
        self.workspace_dir = self.base_dir / "workspace"
        self.logs_dir = self.base_dir / "logs"
        self.output_dir = self.base_dir / "output"

        self.workspace_dir.mkdir(parents=True, exist_ok=True)
        self.logs_dir.mkdir(parents=True, exist_ok=True)
        self.output_dir.mkdir(parents=True, exist_ok=True)

    def _resolve_safe_path(self, relative_path: str) -> Path:
        """Resolve path and ensure it remains confined inside workspace_dir."""
        target = (self.workspace_dir / relative_path).resolve()
        if not str(target).startswith(str(self.workspace_dir.resolve())):
            raise ValueError(f"Access denied: Path traversal attempted outside workspace: {relative_path}")
        return target

    def write_file(self, relative_path: str, content: str) -> Dict[str, Any]:
        target = self._resolve_safe_path(relative_path)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content, encoding="utf-8")
        return {"status": "success", "file": str(target.relative_to(self.workspace_dir)), "bytes": len(content)}

    def read_file(self, relative_path: str) -> Dict[str, Any]:
        target = self._resolve_safe_path(relative_path)
        if not target.exists() or not target.is_file():
            raise FileNotFoundError(f"File not found: {relative_path}")
        content = target.read_text(encoding="utf-8", errors="replace")
        return {"status": "success", "file": str(target.relative_to(self.workspace_dir)), "content": content}

    def edit_file(self, relative_path: str, target_str: str, replacement: str) -> Dict[str, Any]:
        target = self._resolve_safe_path(relative_path)
        if not target.exists() or not target.is_file():
            raise FileNotFoundError(f"File not found: {relative_path}")
        content = target.read_text(encoding="utf-8", errors="replace")
        if target_str not in content:
            raise ValueError(f"Target string not found in {relative_path}")
        new_content = content.replace(target_str, replacement)
        target.write_text(new_content, encoding="utf-8")
        return {"status": "success", "file": str(target.relative_to(self.workspace_dir))}

    def list_dir(self, relative_path: str = ".") -> List[str]:
        target = self._resolve_safe_path(relative_path)
        if not target.exists():
            return []
        items = []
        for item in target.iterdir():
            rel = item.relative_to(self.workspace_dir)
            items.append(f"{rel}{'/' if item.is_dir() else ''}")
        return sorted(items)

    async def execute_command(self, command: str, timeout: float = 30.0) -> Dict[str, Any]:
        """Execute a shell command within the workspace directory with timeout and safety checks."""
        # Check command blacklist
        for dangerous in DANGEROUS_COMMANDS:
            if dangerous in command:
                raise PermissionError(f"Command blocked by safety policy: {command}")

        log_file = self.logs_dir / f"cmd_{os.times()[4]}.log"
        proc = await asyncio.create_subprocess_shell(
            command,
            cwd=str(self.workspace_dir),
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.PIPE
        )

        try:
            stdout_data, stderr_data = await asyncio.wait_for(proc.communicate(), timeout=timeout)
            out_str = stdout_data.decode("utf-8", errors="replace")
            err_str = stderr_data.decode("utf-8", errors="replace")
            exit_code = proc.returncode

            # Log to logs_dir
            log_file.write_text(f"COMMAND: {command}\nEXIT: {exit_code}\n--- STDOUT ---\n{out_str}\n--- STDERR ---\n{err_str}")

            return {
                "exit_code": exit_code,
                "stdout": out_str[:3000],
                "stderr": err_str[:3000],
                "timed_out": False
            }
        except asyncio.TimeoutError:
            proc.kill()
            log_file.write_text(f"COMMAND: {command}\nTIMED OUT after {timeout}s")
            return {
                "exit_code": -1,
                "stdout": "",
                "stderr": f"Command timed out after {timeout} seconds",
                "timed_out": True
            }

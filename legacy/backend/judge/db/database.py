import aiosqlite
import json
from pathlib import Path
from typing import List, Optional, Dict, Any
from datetime import datetime, timezone
from judge.config import DB_PATH
from judge.models.schemas import SessionOut, ExecutionOut, ExecutionStatus, ExecutionMode, EvaluationOut

SCHEMA_PATH = Path(__file__).parent / "schema.sql"

class Database:
    def __init__(self, db_path: Path = DB_PATH):
        self.db_path = db_path

    async def init_db(self):
        """Initialize database tables and indexes."""
        self.db_path.parent.mkdir(parents=True, exist_ok=True)
        async with aiosqlite.connect(self.db_path) as db:
            with open(SCHEMA_PATH, "r") as f:
                await db.executescript(f.read())
            await db.commit()

    async def create_session(
        self,
        session_id: str,
        title: str,
        prompt: str,
        mode: str,
        executions: List[Dict[str, Any]]
    ):
        async with aiosqlite.connect(self.db_path) as db:
            await db.execute(
                "INSERT OR REPLACE INTO sessions (id, title, prompt, mode) VALUES (?, ?, ?, ?)",
                (session_id, title, prompt, mode)
            )
            for ex in executions:
                await db.execute(
                    """
                    INSERT INTO executions (
                        id, session_id, provider_id, model_id, column_index,
                        status, workspace_path
                    ) VALUES (?, ?, ?, ?, ?, ?, ?)
                    """,
                    (
                        ex["id"],
                        session_id,
                        ex["provider_id"],
                        ex["model_id"],
                        ex["column_index"],
                        ex.get("status", "pending"),
                        ex.get("workspace_path")
                    )
                )
            await db.commit()

    async def update_execution_start(self, execution_id: str):
        now = datetime.now(timezone.utc).isoformat()
        async with aiosqlite.connect(self.db_path) as db:
            await db.execute(
                "UPDATE executions SET status = 'running', start_time = ? WHERE id = ?",
                (now, execution_id)
            )
            await db.commit()

    async def update_execution_result(
        self,
        execution_id: str,
        status: str,
        final_output: str,
        input_tokens: int,
        output_tokens: int,
        duration_ms: float,
        estimated_cost: float,
        error_message: Optional[str] = None,
        workspace_path: Optional[str] = None
    ):
        now = datetime.now(timezone.utc).isoformat()
        async with aiosqlite.connect(self.db_path) as db:
            await db.execute(
                """
                UPDATE executions SET
                    status = ?,
                    final_output = ?,
                    input_tokens = ?,
                    output_tokens = ?,
                    duration_ms = ?,
                    estimated_cost = ?,
                    error_message = ?,
                    workspace_path = COALESCE(?, workspace_path),
                    end_time = ?
                WHERE id = ?
                """,
                (status, final_output, input_tokens, output_tokens, duration_ms, estimated_cost, error_message, workspace_path, now, execution_id)
            )
            await db.commit()

    async def append_event(self, execution_id: str, event_type: str, payload: Dict[str, Any]):
        async with aiosqlite.connect(self.db_path) as db:
            await db.execute(
                "INSERT INTO execution_events (execution_id, event_type, payload_json) VALUES (?, ?, ?)",
                (execution_id, event_type, json.dumps(payload))
            )
            await db.commit()

    async def get_session(self, session_id: str) -> Optional[SessionOut]:
        async with aiosqlite.connect(self.db_path) as db:
            db.row_factory = aiosqlite.Row
            cursor = await db.execute("SELECT * FROM sessions WHERE id = ?", (session_id,))
            session_row = await cursor.fetchone()
            if not session_row:
                return None

            cursor = await db.execute("SELECT * FROM executions WHERE session_id = ? ORDER BY column_index ASC", (session_id,))
            exec_rows = await cursor.fetchall()

            executions = []
            for er in exec_rows:
                executions.append(ExecutionOut(
                    id=er["id"],
                    session_id=er["session_id"],
                    provider_id=er["provider_id"],
                    model_id=er["model_id"],
                    column_index=er["column_index"],
                    status=ExecutionStatus(er["status"]),
                    start_time=datetime.fromisoformat(er["start_time"]) if er["start_time"] else None,
                    end_time=datetime.fromisoformat(er["end_time"]) if er["end_time"] else None,
                    duration_ms=er["duration_ms"] or 0.0,
                    input_tokens=er["input_tokens"] or 0,
                    output_tokens=er["output_tokens"] or 0,
                    estimated_cost=er["estimated_cost"] or 0.0,
                    error_message=er["error_message"],
                    final_output=er["final_output"] or "",
                    workspace_path=er["workspace_path"]
                ))

            return SessionOut(
                id=session_row["id"],
                title=session_row["title"],
                prompt=session_row["prompt"],
                mode=ExecutionMode(session_row["mode"]),
                created_at=datetime.fromisoformat(session_row["created_at"]) if session_row["created_at"] else datetime.now(timezone.utc),
                executions=executions
            )

    async def list_sessions(self, limit: int = 50) -> List[SessionOut]:
        async with aiosqlite.connect(self.db_path) as db:
            db.row_factory = aiosqlite.Row
            cursor = await db.execute("SELECT id FROM sessions ORDER BY created_at DESC LIMIT ?", (limit,))
            rows = await cursor.fetchall()
            sessions = []
            for r in rows:
                s = await self.get_session(r["id"])
                if s:
                    sessions.append(s)
            return sessions

    async def add_evaluation(
        self,
        eval_id: str,
        session_id: str,
        execution_id: Optional[str],
        evaluator_type: str,
        metric_name: str,
        score: Optional[float],
        feedback: Optional[str]
    ) -> EvaluationOut:
        now = datetime.now(timezone.utc)
        async with aiosqlite.connect(self.db_path) as db:
            await db.execute(
                """
                INSERT INTO evaluations (id, session_id, execution_id, evaluator_type, metric_name, score, feedback, created_at)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?)
                """,
                (eval_id, session_id, execution_id, evaluator_type, metric_name, score, feedback, now.isoformat())
            )
            await db.commit()
            return EvaluationOut(
                id=eval_id,
                session_id=session_id,
                execution_id=execution_id,
                evaluator_type=evaluator_type,
                metric_name=metric_name,
                score=score,
                feedback=feedback,
                created_at=now
            )

    async def get_evaluations(self, session_id: str) -> List[EvaluationOut]:
        async with aiosqlite.connect(self.db_path) as db:
            db.row_factory = aiosqlite.Row
            cursor = await db.execute("SELECT * FROM evaluations WHERE session_id = ? ORDER BY created_at ASC", (session_id,))
            rows = await cursor.fetchall()
            return [
                EvaluationOut(
                    id=r["id"],
                    session_id=r["session_id"],
                    execution_id=r["execution_id"],
                    evaluator_type=r["evaluator_type"],
                    metric_name=r["metric_name"],
                    score=r["score"],
                    feedback=r["feedback"],
                    created_at=datetime.fromisoformat(r["created_at"]) if r["created_at"] else datetime.now(timezone.utc)
                )
                for r in rows
            ]

    async def delete_session(self, session_id: str):
        async with aiosqlite.connect(self.db_path) as db:
            await db.execute("DELETE FROM sessions WHERE id = ?", (session_id,))
            await db.commit()

db = Database()

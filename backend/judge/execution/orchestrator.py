import uuid
import asyncio
from typing import Dict, List, Optional, Set
from judge.models.schemas import CreateSessionRequest, SessionOut, ModelTarget, ExecutionMode
from judge.models.events import ExecutionEvent, EventType
from judge.execution.runner import ExecutionRunner
from judge.security.keystore import keystore
from judge.db.database import db

class ExecutionOrchestrator:
    """Coordinates parallel model and agent executions and manages SSE event pipelines."""

    def __init__(self):
        # session_id -> dict of execution_id -> ExecutionRunner
        self._active_runners: Dict[str, Dict[str, ExecutionRunner]] = {}
        # session_id -> list of subscriber asyncio.Queue
        self._subscribers: Dict[str, List[asyncio.Queue]] = {}

    def subscribe(self, session_id: str) -> asyncio.Queue:
        q: asyncio.Queue = asyncio.Queue()
        if session_id not in self._subscribers:
            self._subscribers[session_id] = []
        self._subscribers[session_id].append(q)
        return q

    def unsubscribe(self, session_id: str, q: asyncio.Queue):
        if session_id in self._subscribers:
            if q in self._subscribers[session_id]:
                self._subscribers[session_id].remove(q)
            if not self._subscribers[session_id]:
                del self._subscribers[session_id]

    async def broadcast_event(self, event: ExecutionEvent):
        session_id = event.session_id
        if session_id in self._subscribers:
            for q in list(self._subscribers[session_id]):
                try:
                    await q.put(event)
                except Exception:
                    pass

    async def start_session(self, req: CreateSessionRequest, session_id: Optional[str] = None) -> SessionOut:
        session_id = session_id or str(uuid.uuid4())
        title = req.title or (req.prompt[:40] + "..." if len(req.prompt) > 40 else req.prompt)

        execution_specs = []
        runners: Dict[str, ExecutionRunner] = {}

        for idx, target in enumerate(req.models):
            exec_id = str(uuid.uuid4())
            # Resolve API key & endpoint
            api_key = keystore.get_key(target.provider_id)
            base_url = target.custom_endpoint or keystore.get_base_url(target.provider_id)

            runner = ExecutionRunner(
                session_id=session_id,
                execution_id=exec_id,
                column_index=target.column_index if target.column_index is not None else idx,
                provider_id=target.provider_id,
                model_id=target.model_id,
                prompt=req.prompt,
                mode=req.mode,
                temperature=target.temperature,
                max_tokens=target.max_tokens,
                custom_endpoint=base_url,
                api_key=api_key,
                event_callback=self.broadcast_event
            )
            runners[exec_id] = runner

            execution_specs.append({
                "id": exec_id,
                "provider_id": target.provider_id,
                "model_id": target.model_id,
                "column_index": target.column_index if target.column_index is not None else idx,
                "status": "pending"
            })

        # Save session to DB
        await db.create_session(
            session_id=session_id,
            title=title,
            prompt=req.prompt,
            mode=req.mode.value,
            executions=execution_specs
        )

        self._active_runners[session_id] = runners

        # Launch all runners concurrently in the background
        for runner in runners.values():
            asyncio.create_task(self._run_and_cleanup(session_id, runner))

        session = await db.get_session(session_id)
        return session

    async def _run_and_cleanup(self, session_id: str, runner: ExecutionRunner):
        try:
            await runner.run()
        finally:
            # Check if all runners for this session have finished
            if session_id in self._active_runners:
                all_done = all(
                    r.status.value in ("completed", "failed", "cancelled")
                    for r in self._active_runners[session_id].values()
                )
                if all_done:
                    # Keep runners in memory briefly for inspection, then clean
                    pass

    def cancel_execution(self, session_id: str, execution_id: Optional[str] = None):
        """Cancel a single execution or all executions in a session."""
        if session_id not in self._active_runners:
            return
        runners = self._active_runners[session_id]
        if execution_id:
            if execution_id in runners:
                runners[execution_id].cancel()
        else:
            for r in runners.values():
                r.cancel()

    async def retry_execution(self, session_id: str, execution_id: str):
        """Retry an individual model execution."""
        session = await db.get_session(session_id)
        if not session:
            return
        exec_record = next((e for e in session.executions if e.id == execution_id), None)
        if not exec_record:
            return

        api_key = keystore.get_key(exec_record.provider_id)
        base_url = keystore.get_base_url(exec_record.provider_id)

        runner = ExecutionRunner(
            session_id=session_id,
            execution_id=execution_id,
            column_index=exec_record.column_index,
            provider_id=exec_record.provider_id,
            model_id=exec_record.model_id,
            prompt=session.prompt,
            mode=session.mode,
            custom_endpoint=base_url,
            api_key=api_key,
            event_callback=self.broadcast_event
        )

        if session_id not in self._active_runners:
            self._active_runners[session_id] = {}
        self._active_runners[session_id][execution_id] = runner

        asyncio.create_task(self._run_and_cleanup(session_id, runner))

orchestrator = ExecutionOrchestrator()

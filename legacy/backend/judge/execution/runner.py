import time
import asyncio
from typing import Callable, Awaitable, Optional, Dict, Any, List
from judge.models.schemas import ExecutionStatus, ExecutionMode
from judge.models.events import ExecutionEvent, EventType
from judge.providers.registry import registry
from judge.db.database import db
from judge.agents.agent import AutonomousAgentRunner

class ExecutionRunner:
    """Manages independent execution lifecycle for a single model column."""

    def __init__(
        self,
        session_id: str,
        execution_id: str,
        column_index: int,
        provider_id: str,
        model_id: str,
        prompt: str,
        mode: ExecutionMode = ExecutionMode.MODEL,
        temperature: float = 0.7,
        max_tokens: Optional[int] = None,
        custom_endpoint: Optional[str] = None,
        api_key: Optional[str] = None,
        event_callback: Optional[Callable[[ExecutionEvent], Awaitable[None]]] = None,
        workspace_path: Optional[str] = None
    ):
        self.session_id = session_id
        self.execution_id = execution_id
        self.column_index = column_index
        self.provider_id = provider_id
        self.model_id = model_id
        self.prompt = prompt
        self.mode = mode
        self.temperature = temperature
        self.max_tokens = max_tokens
        self.custom_endpoint = custom_endpoint
        self.api_key = api_key or ""
        self.event_callback = event_callback
        self.workspace_path = workspace_path

        self.stop_event = asyncio.Event()
        self.status = ExecutionStatus.PENDING
        self.accumulated_text = ""
        self.input_tokens = 0
        self.output_tokens = 0
        self.duration_ms = 0.0
        self.estimated_cost = 0.0
        self.error_message: Optional[str] = None

    async def emit(self, event_type: EventType, payload: Dict[str, Any]):
        event = ExecutionEvent(
            session_id=self.session_id,
            execution_id=self.execution_id,
            column_index=self.column_index,
            event_type=event_type,
            payload=payload
        )
        if self.event_callback:
            await self.event_callback(event)
        # Record event in db asynchronously
        try:
            await db.append_event(self.execution_id, event_type.value, payload)
        except Exception:
            pass

    def cancel(self):
        """Signal cancellation for this runner."""
        self.stop_event.set()

    async def run(self):
        self.status = ExecutionStatus.RUNNING
        await db.update_execution_start(self.execution_id)
        start_time = time.perf_counter()

        await self.emit(EventType.EXECUTION_STARTED, {
            "model_id": self.model_id,
            "provider_id": self.provider_id,
            "column_index": self.column_index
        })

        adapter = registry.get(self.provider_id)
        if not adapter:
            self.status = ExecutionStatus.FAILED
            self.error_message = f"Unsupported provider: {self.provider_id}"
            await self.emit(EventType.ERROR_OCCURRED, {"error": self.error_message})
            await self._finalize(start_time)
            return

        # Route by execution mode
        if self.mode == ExecutionMode.AGENT:
            agent = AutonomousAgentRunner(
                session_id=self.session_id,
                model_id=self.model_id,
                provider_id=self.provider_id,
                prompt=self.prompt,
                api_key=self.api_key,
                custom_endpoint=self.custom_endpoint,
                emit_fn=self.emit
            )
            self.workspace_path = agent.workspace_path
            try:
                self.accumulated_text = await agent.run(stop_event=self.stop_event)
                if self.stop_event.is_set():
                    self.status = ExecutionStatus.CANCELLED
                else:
                    self.status = ExecutionStatus.COMPLETED
                    await self.emit(EventType.EXECUTION_COMPLETED, {
                        "output": self.accumulated_text,
                        "workspace": self.workspace_path
                    })
            except Exception as e:
                self.status = ExecutionStatus.FAILED
                self.error_message = str(e)
                await self.emit(EventType.ERROR_OCCURRED, {"error": str(e)})

            await self._finalize(start_time, adapter)
            return

        # Prepare messages
        messages = [{"role": "user", "content": self.prompt}]

        try:
            # Stream response chunks from provider adapter
            async for chunk in adapter.stream_chat(
                model_id=self.model_id,
                messages=messages,
                api_key=self.api_key,
                base_url=self.custom_endpoint,
                temperature=self.temperature,
                max_tokens=self.max_tokens,
                stop_event=self.stop_event
            ):
                if self.stop_event.is_set():
                    self.status = ExecutionStatus.CANCELLED
                    await self.emit(EventType.EXECUTION_CANCELLED, {"reason": "User stopped execution"})
                    break

                if chunk.error:
                    self.status = ExecutionStatus.FAILED
                    self.error_message = chunk.error
                    await self.emit(EventType.ERROR_OCCURRED, {"error": chunk.error})
                    break

                if chunk.delta_text:
                    self.accumulated_text += chunk.delta_text
                    await self.emit(EventType.TEXT_STREAMED, {"delta": chunk.delta_text})

                if chunk.input_tokens is not None and chunk.input_tokens > self.input_tokens:
                    self.input_tokens = chunk.input_tokens

                if chunk.output_tokens is not None and chunk.output_tokens > self.output_tokens:
                    self.output_tokens = chunk.output_tokens

                # Real-time metrics
                cur_duration = (time.perf_counter() - start_time) * 1000.0
                est_cost = adapter.estimate_cost(self.model_id, self.input_tokens, self.output_tokens)
                await self.emit(EventType.METRICS_UPDATED, {
                    "duration_ms": round(cur_duration, 2),
                    "input_tokens": self.input_tokens,
                    "output_tokens": self.output_tokens,
                    "estimated_cost": est_cost
                })

            if self.status == ExecutionStatus.RUNNING:
                self.status = ExecutionStatus.COMPLETED
                await self.emit(EventType.EXECUTION_COMPLETED, {
                    "output": self.accumulated_text,
                    "input_tokens": self.input_tokens,
                    "output_tokens": self.output_tokens
                })

        except Exception as e:
            self.status = ExecutionStatus.FAILED
            self.error_message = str(e)
            await self.emit(EventType.ERROR_OCCURRED, {"error": str(e)})

        await self._finalize(start_time, adapter)

    async def _finalize(self, start_time: float, adapter=None):
        self.duration_ms = (time.perf_counter() - start_time) * 1000.0
        if adapter:
            # Estimate tokens if not directly reported
            if self.input_tokens == 0:
                self.input_tokens = max(1, len(self.prompt) // 4)
            if self.output_tokens == 0:
                self.output_tokens = max(1, len(self.accumulated_text) // 4)
            self.estimated_cost = adapter.estimate_cost(self.model_id, self.input_tokens, self.output_tokens)

        await db.update_execution_result(
            execution_id=self.execution_id,
            status=self.status.value,
            final_output=self.accumulated_text,
            input_tokens=self.input_tokens,
            output_tokens=self.output_tokens,
            duration_ms=round(self.duration_ms, 2),
            estimated_cost=self.estimated_cost,
            error_message=self.error_message,
            workspace_path=self.workspace_path
        )

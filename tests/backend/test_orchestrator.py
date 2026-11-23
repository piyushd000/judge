import pytest
import asyncio
import uuid
from judge.models.schemas import CreateSessionRequest, ModelTarget, ExecutionMode
from judge.execution.orchestrator import orchestrator
from judge.db.database import db

@pytest.mark.asyncio
async def test_parallel_execution_orchestrator():
    await db.init_db()

    session_id = f"test-session-multi-{uuid.uuid4()}"
    # Pre-subscribe before start
    queue = orchestrator.subscribe(session_id)
    events = []

    req = CreateSessionRequest(
        prompt="Explain photosynthesis",
        mode=ExecutionMode.MODEL,
        models=[
            ModelTarget(provider_id="mock", model_id="judge-mock-fast", column_index=0),
            ModelTarget(provider_id="mock", model_id="judge-mock-reasoner", column_index=1),
            ModelTarget(provider_id="mock", model_id="judge-mock-coder", column_index=2),
        ]
    )

    session = await orchestrator.start_session(req, session_id=session_id)
    assert session is not None
    assert len(session.executions) == 3

    # Wait for all executions to finish in DB
    for _ in range(50):
        await asyncio.sleep(0.1)
        up = await db.get_session(session.id)
        if all(e.status.value in ("completed", "failed") for e in up.executions):
            break

    # Verify db status
    updated_session = await db.get_session(session.id)
    for ex in updated_session.executions:
        assert ex.status.value == "completed"
        assert ex.output_tokens > 0
        assert len(ex.final_output) > 20
        assert ex.duration_ms > 0

@pytest.mark.asyncio
async def test_failure_isolation():
    await db.init_db()

    # Model 1 triggers error, Model 0 succeeds
    req = CreateSessionRequest(
        prompt="trigger_error in model 1",
        mode=ExecutionMode.MODEL,
        models=[
            ModelTarget(provider_id="mock", model_id="judge-mock-fast", column_index=0),
            ModelTarget(provider_id="mock", model_id="judge-mock-fast", column_index=1),
        ]
    )

    session = await orchestrator.start_session(req)
    # Wait for completion
    await asyncio.sleep(1.5)

    updated_session = await db.get_session(session.id)
    assert len(updated_session.executions) == 2
    # Both executed independently
    statuses = [e.status.value for e in updated_session.executions]
    assert "failed" in statuses
    assert all(e.status.value in ("completed", "failed") for e in updated_session.executions)

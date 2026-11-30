import pytest
import asyncio
import uuid
from judge.agents.sandbox import AgentSandbox
from judge.models.schemas import CreateSessionRequest, ModelTarget, ExecutionMode
from judge.execution.orchestrator import orchestrator
from judge.db.database import db

def test_sandbox_path_confinement():
    session_id = f"test-sandbox-{uuid.uuid4()}"
    sandbox = AgentSandbox(session_id, "test-model")

    # Safe file write & read
    res = sandbox.write_file("nested/test.txt", "hello world")
    assert res["status"] == "success"

    read_res = sandbox.read_file("nested/test.txt")
    assert read_res["content"] == "hello world"

    # Path traversal attempt MUST fail
    with pytest.raises(ValueError):
        sandbox.write_file("../../../etc/malicious.txt", "evil")

    with pytest.raises(ValueError):
        sandbox.read_file("../../secret.txt")

@pytest.mark.asyncio
async def test_sandbox_command_execution():
    session_id = f"test-cmd-{uuid.uuid4()}"
    sandbox = AgentSandbox(session_id, "test-model")

    # Safe command
    cmd_res = await sandbox.execute_command("echo 'judge test'")
    assert cmd_res["exit_code"] == 0
    assert "judge test" in cmd_res["stdout"]

    # Blocked dangerous command
    with pytest.raises(PermissionError):
        await sandbox.execute_command("rm -rf /")

@pytest.mark.asyncio
async def test_agent_mode_parallel_orchestration():
    await db.init_db()

    session_id = f"test-agent-session-{uuid.uuid4()}"
    req = CreateSessionRequest(
        prompt="Write a Python script that computes factorial and execute it",
        mode=ExecutionMode.AGENT,
        models=[
            ModelTarget(provider_id="mock", model_id="judge-mock-coder", column_index=0),
            ModelTarget(provider_id="mock", model_id="judge-mock-fast", column_index=1),
        ]
    )

    session = await orchestrator.start_session(req, session_id=session_id)
    assert session.mode == ExecutionMode.AGENT

    # Wait for completion
    for _ in range(50):
        await asyncio.sleep(0.1)
        up = await db.get_session(session.id)
        if all(e.status.value in ("completed", "failed") for e in up.executions):
            break

    updated = await db.get_session(session.id)
    for ex in updated.executions:
        assert ex.status.value == "completed"
        assert ex.workspace_path is not None
        assert "Autonomous Agent Workflow" in ex.final_output

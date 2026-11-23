import pytest
import os
from pathlib import Path
from judge.db.database import Database
from judge.security.keystore import SecureKeyStore

@pytest.mark.asyncio
async def test_database_lifecycle(tmp_path: Path):
    db_file = tmp_path / "test_judge.db"
    db = Database(db_file)
    await db.init_db()

    # Create session
    session_id = "test-session-123"
    await db.create_session(
        session_id=session_id,
        title="Test Session",
        prompt="Explain quantum entanglement",
        mode="model",
        executions=[
            {
                "id": "exec-1",
                "provider_id": "openai",
                "model_id": "gpt-4o",
                "column_index": 0,
                "status": "pending"
            },
            {
                "id": "exec-2",
                "provider_id": "anthropic",
                "model_id": "claude-3-7-sonnet",
                "column_index": 1,
                "status": "pending"
            }
        ]
    )

    session = await db.get_session(session_id)
    assert session is not None
    assert session.title == "Test Session"
    assert len(session.executions) == 2

    # Update execution result
    await db.update_execution_result(
        execution_id="exec-1",
        status="completed",
        final_output="Quantum entanglement is...",
        input_tokens=10,
        output_tokens=50,
        duration_ms=1200.5,
        estimated_cost=0.002
    )

    updated = await db.get_session(session_id)
    exec_1 = next(e for e in updated.executions if e.id == "exec-1")
    assert exec_1.status.value == "completed"
    assert exec_1.output_tokens == 50
    assert exec_1.duration_ms == 1200.5

    # Add evaluation
    eval_item = await db.add_evaluation(
        eval_id="eval-1",
        session_id=session_id,
        execution_id="exec-1",
        evaluator_type="human",
        metric_name="accuracy",
        score=9.5,
        feedback="Very clear explanation"
    )
    assert eval_item.score == 9.5

    evals = await db.get_evaluations(session_id)
    assert len(evals) == 1
    assert evals[0].feedback == "Very clear explanation"

def test_keystore_encryption(tmp_path: Path):
    keystore_file = tmp_path / "test_keystore.enc"
    ks = SecureKeyStore(keystore_file)

    ks.set_key("openai", "sk-proj-test12345", "https://api.openai.com/v1")
    assert ks.get_key("openai") == "sk-proj-test12345"
    assert ks.get_base_url("openai") == "https://api.openai.com/v1"

    # Verify file is not plaintext
    content = keystore_file.read_bytes()
    assert b"sk-proj-test12345" not in content

    ks.remove_key("openai")
    assert ks.get_key("openai") is None

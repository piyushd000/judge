import pytest
from judge.providers.registry import registry
from judge.providers.mock_adapter import MockAdapter

@pytest.mark.asyncio
async def test_mock_adapter_streaming():
    mock = registry.get("mock")
    assert mock is not None
    assert isinstance(mock, MockAdapter)

    # Test listing models
    models = await mock.list_models("")
    assert "judge-mock-fast" in models

    # Test connection
    ok = await mock.test_connection("")
    assert ok is True

    # Test streaming
    messages = [{"role": "user", "content": "Explain gravity"}]
    streamed_text = ""
    in_toks = 0
    out_toks = 0
    finish = None

    async for chunk in mock.stream_chat("judge-mock-fast", messages, ""):
        if chunk.delta_text:
            streamed_text += chunk.delta_text
        if chunk.input_tokens:
            in_toks = chunk.input_tokens
        if chunk.output_tokens:
            out_toks = chunk.output_tokens
        if chunk.finish_reason:
            finish = chunk.finish_reason

    assert "Fast Model" in streamed_text
    assert in_toks > 0
    assert out_toks > 0
    assert finish == "stop"

    cost = mock.estimate_cost("judge-mock-fast", in_toks, out_toks)
    assert cost >= 0.0

@pytest.mark.asyncio
async def test_mock_adapter_error_trigger():
    mock = registry.get("mock")
    messages = [{"role": "user", "content": "trigger_error now"}]
    chunks = []
    async for chunk in mock.stream_chat("judge-mock-fast", messages, ""):
        chunks.append(chunk)

    assert any(c.error is not None for c in chunks)

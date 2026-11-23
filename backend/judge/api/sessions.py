import asyncio
from fastapi import APIRouter, HTTPException, Request
from fastapi.responses import StreamingResponse
from judge.models.schemas import CreateSessionRequest, SessionOut
from judge.execution.orchestrator import orchestrator
from judge.db.database import db

router = APIRouter(prefix="/api/sessions", tags=["sessions"])

@router.post("", response_model=SessionOut)
async def create_session(req: CreateSessionRequest):
    if not req.prompt.strip():
        raise HTTPException(status_code=400, detail="Prompt cannot be empty")
    if not req.models:
        raise HTTPException(status_code=400, detail="At least one model must be selected")
    session = await orchestrator.start_session(req)
    return session

@router.get("/{session_id}", response_model=SessionOut)
async def get_session(session_id: str):
    session = await db.get_session(session_id)
    if not session:
        raise HTTPException(status_code=404, detail="Session not found")
    return session

@router.get("/{session_id}/stream")
async def stream_session_events(session_id: str, request: Request):
    """Server-Sent Events (SSE) stream for real-time model execution events."""
    session = await db.get_session(session_id)
    if not session:
        raise HTTPException(status_code=404, detail="Session not found")

    queue = orchestrator.subscribe(session_id)

    async def event_generator():
        try:
            while True:
                if await request.is_disconnected():
                    break
                try:
                    event = await asyncio.wait_for(queue.get(), timeout=1.0)
                    yield event.to_sse()
                except asyncio.TimeoutError:
                    # Keep-alive heartbeat comment
                    yield ": ping\n\n"
        finally:
            orchestrator.unsubscribe(session_id, queue)

    return StreamingResponse(
        event_generator(),
        media_type="text/event-stream",
        headers={
            "Cache-Control": "no-cache",
            "Connection": "keep-alive",
            "X-Accel-Buffering": "no"
        }
    )

@router.post("/{session_id}/cancel")
async def cancel_session(session_id: str, execution_id: str = None):
    orchestrator.cancel_execution(session_id, execution_id)
    return {"status": "cancelled", "session_id": session_id, "execution_id": execution_id}

@router.post("/{session_id}/retry")
async def retry_session_execution(session_id: str, execution_id: str):
    await orchestrator.retry_execution(session_id, execution_id)
    return {"status": "retrying", "session_id": session_id, "execution_id": execution_id}

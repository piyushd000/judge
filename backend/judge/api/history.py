from typing import List
from fastapi import APIRouter, HTTPException, Query
from judge.models.schemas import SessionOut
from judge.db.database import db

router = APIRouter(prefix="/api/history", tags=["history"])

@router.get("", response_model=List[SessionOut])
async def list_history(limit: int = Query(default=50, le=100)):
    sessions = await db.list_sessions(limit=limit)
    return sessions

@router.delete("/{session_id}")
async def delete_history_session(session_id: str):
    session = await db.get_session(session_id)
    if not session:
        raise HTTPException(status_code=404, detail="Session not found")
    await db.delete_session(session_id)
    return {"status": "deleted", "session_id": session_id}

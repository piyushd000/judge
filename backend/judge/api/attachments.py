import uuid
import shutil
import hashlib
from pathlib import Path
from fastapi import APIRouter, UploadFile, File, HTTPException
from fastapi.responses import FileResponse
from judge.config import ATTACHMENTS_DIR
from judge.db.database import db
import aiosqlite

router = APIRouter(prefix="/api/attachments", tags=["attachments"])

@router.post("/upload")
async def upload_attachment(file: UploadFile = File(...)):
    if not file.filename:
        raise HTTPException(status_code=400, detail="Filename required")

    att_id = str(uuid.uuid4())
    clean_name = Path(file.filename).name
    dest_path = ATTACHMENTS_DIR / f"{att_id}_{clean_name}"

    hasher = hashlib.sha256()
    size = 0
    with open(dest_path, "wb") as f:
        while chunk := await file.read(65536):
            hasher.update(chunk)
            f.write(chunk)
            size += len(chunk)

    mime_type = file.content_type or "application/octet-stream"

    # Insert into database
    async with aiosqlite.connect(db.db_path) as conn:
        await conn.execute(
            """
            INSERT INTO attachments (id, session_id, filename, file_path, file_size, mime_type)
            VALUES (?, ?, ?, ?, ?, ?)
            """,
            (att_id, "pending", clean_name, str(dest_path), size, mime_type)
        )
        await conn.commit()

    return {
        "id": att_id,
        "filename": clean_name,
        "file_size": size,
        "mime_type": mime_type,
        "sha256": hasher.hexdigest()
    }

@router.get("/{att_id}")
async def get_attachment(att_id: str):
    async with aiosqlite.connect(db.db_path) as conn:
        conn.row_factory = aiosqlite.Row
        cursor = await conn.execute("SELECT * FROM attachments WHERE id = ?", (att_id,))
        row = await cursor.fetchone()
        if not row:
            raise HTTPException(status_code=404, detail="Attachment not found")

        path = Path(row["file_path"])
        if not path.exists():
            raise HTTPException(status_code=404, detail="File on disk not found")

        return FileResponse(path, filename=row["filename"], media_type=row["mime_type"])

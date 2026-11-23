from contextlib import asynccontextmanager
from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from judge.db.database import db
from judge.api.sessions import router as sessions_router
from judge.api.providers import router as providers_router
from judge.api.history import router as history_router
from judge.api.evaluation import router as evaluation_router
from judge.api.attachments import router as attachments_router
from judge.api.benchmark import router as benchmark_router

@asynccontextmanager
async def lifespan(app: FastAPI):
    # Initialize database on startup
    await db.init_db()
    yield

app = FastAPI(
    title="Judge Engine API",
    version="1.0.0",
    description="Backend engine for Judge - Multi-Model AI Evaluation Harness",
    lifespan=lifespan
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(sessions_router)
app.include_router(providers_router)
app.include_router(history_router)
app.include_router(evaluation_router)
app.include_router(attachments_router)
app.include_router(benchmark_router)

@app.get("/api/health")
async def health_check():
    return {"status": "ok", "app": "judge", "version": "1.0.0"}

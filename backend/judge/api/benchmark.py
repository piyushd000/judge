import uuid
from typing import List, Optional, Dict, Any
from fastapi import APIRouter, HTTPException, Response
from pydantic import BaseModel, Field
from judge.models.schemas import ModelTarget
from judge.benchmarks.runner import BenchmarkRunner
from judge.benchmarks.reporter import BenchmarkReporter

router = APIRouter(prefix="/api/benchmark", tags=["benchmark"])

# In-memory storage for completed benchmark runs
BENCHMARK_RUNS: Dict[str, Dict[str, Any]] = {}

class BenchmarkRunRequest(BaseModel):
    models: List[ModelTarget]
    level: str = Field(default="quick")  # 'quick' | 'standard' | 'frontier'

@router.post("/run")
async def run_benchmark(req: BenchmarkRunRequest):
    if not req.models:
        raise HTTPException(status_code=400, detail="At least one model is required to benchmark")

    run_id = str(uuid.uuid4())
    runner = BenchmarkRunner(run_id=run_id)

    results = await runner.execute_benchmark(
        models=req.models,
        level=req.level
    )

    BENCHMARK_RUNS[run_id] = results
    return results

@router.get("/{run_id}")
async def get_benchmark_results(run_id: str):
    if run_id not in BENCHMARK_RUNS:
        raise HTTPException(status_code=404, detail="Benchmark run not found")
    return BENCHMARK_RUNS[run_id]

@router.get("/{run_id}/export/html")
async def export_benchmark_html(run_id: str):
    if run_id not in BENCHMARK_RUNS:
        raise HTTPException(status_code=404, detail="Benchmark run not found")
    html_content = BenchmarkReporter.generate_html_report(BENCHMARK_RUNS[run_id])
    return Response(
        content=html_content,
        media_type="text/html",
        headers={
            "Content-Disposition": f"attachment; filename=judge-benchmark-{run_id[:8]}.html"
        }
    )

@router.get("/{run_id}/export/markdown")
async def export_benchmark_markdown(run_id: str):
    if run_id not in BENCHMARK_RUNS:
        raise HTTPException(status_code=404, detail="Benchmark run not found")
    md_content = BenchmarkReporter.generate_markdown_report(BENCHMARK_RUNS[run_id])
    return Response(
        content=md_content,
        media_type="text/markdown",
        headers={
            "Content-Disposition": f"attachment; filename=judge-benchmark-{run_id[:8]}.md"
        }
    )

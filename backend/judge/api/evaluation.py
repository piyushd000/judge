import uuid
from typing import List, Optional
from fastapi import APIRouter, HTTPException
from pydantic import BaseModel
from judge.models.schemas import EvaluationIn, EvaluationOut
from judge.db.database import db
from judge.evaluation.metrics import MetricsComparator
from judge.evaluation.automated import AutomatedEvaluator
from judge.evaluation.ai_evaluator import AIEvaluator

router = APIRouter(prefix="/api/evaluation", tags=["evaluation"])

class AIJudgeRequest(BaseModel):
    evaluator_provider_id: str = "mock"
    evaluator_model_id: str = "judge-mock-reasoner"

@router.get("/{session_id}")
async def get_session_evaluations(session_id: str):
    session = await db.get_session(session_id)
    if not session:
        raise HTTPException(status_code=404, detail="Session not found")

    evals = await db.get_evaluations(session_id)
    metrics = MetricsComparator.compare(session.executions)

    # Automated checks on outputs
    automated_checks = {}
    for ex in session.executions:
        if ex.final_output:
            py_res = AutomatedEvaluator.validate_python_code(ex.final_output)
            json_res = AutomatedEvaluator.validate_json_output(ex.final_output)
            automated_checks[ex.id] = {
                "python": py_res,
                "json": json_res
            }

    return {
        "evaluations": evals,
        "metrics_comparison": metrics,
        "automated_checks": automated_checks
    }

@router.post("/{session_id}", response_model=EvaluationOut)
async def submit_human_evaluation(session_id: str, data: EvaluationIn):
    session = await db.get_session(session_id)
    if not session:
        raise HTTPException(status_code=404, detail="Session not found")

    eval_id = str(uuid.uuid4())
    res = await db.add_evaluation(
        eval_id=eval_id,
        session_id=session_id,
        execution_id=data.execution_id,
        evaluator_type=data.evaluator_type,
        metric_name=data.metric_name,
        score=data.score,
        feedback=data.feedback
    )
    return res

@router.post("/{session_id}/ai-judge")
async def run_ai_judge(session_id: str, req: AIJudgeRequest):
    session = await db.get_session(session_id)
    if not session:
        raise HTTPException(status_code=404, detail="Session not found")

    outputs = [
        {"model_id": f"{e.provider_id}/{e.model_id}", "output": e.final_output}
        for e in session.executions
        if e.final_output
    ]
    if not outputs:
        raise HTTPException(status_code=400, detail="No outputs available to evaluate")

    verdict = await AIEvaluator.evaluate_outputs(
        prompt=session.prompt,
        outputs=outputs,
        evaluator_provider_id=req.evaluator_provider_id,
        evaluator_model_id=req.evaluator_model_id
    )

    # Save AI evaluation in db
    eval_id = str(uuid.uuid4())
    await db.add_evaluation(
        eval_id=eval_id,
        session_id=session_id,
        execution_id=None,
        evaluator_type="ai",
        metric_name="comprehensive_verdict",
        score=None,
        feedback=verdict.get("verdict", "")
    )

    return verdict

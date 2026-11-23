from typing import List, Optional, Dict, Any
from enum import Enum
from pydantic import BaseModel, Field
from datetime import datetime

class ExecutionMode(str, Enum):
    MODEL = "model"
    AGENT = "agent"

class ExecutionStatus(str, Enum):
    PENDING = "pending"
    RUNNING = "running"
    COMPLETED = "completed"
    FAILED = "failed"
    CANCELLED = "cancelled"

class ModelTarget(BaseModel):
    provider_id: str
    model_id: str
    display_name: Optional[str] = None
    column_index: int = 0
    temperature: float = 0.7
    max_tokens: Optional[int] = None
    custom_endpoint: Optional[str] = None

class CreateSessionRequest(BaseModel):
    prompt: str
    mode: ExecutionMode = ExecutionMode.MODEL
    models: List[ModelTarget]
    title: Optional[str] = None
    attachment_ids: List[str] = Field(default_factory=list)

class ExecutionOut(BaseModel):
    id: str
    session_id: str
    provider_id: str
    model_id: str
    column_index: int
    status: ExecutionStatus
    start_time: Optional[datetime] = None
    end_time: Optional[datetime] = None
    duration_ms: float = 0.0
    input_tokens: int = 0
    output_tokens: int = 0
    estimated_cost: float = 0.0
    error_message: Optional[str] = None
    final_output: str = ""
    workspace_path: Optional[str] = None

class SessionOut(BaseModel):
    id: str
    title: str
    prompt: str
    mode: ExecutionMode
    created_at: datetime
    executions: List[ExecutionOut] = Field(default_factory=list)

class EvaluationIn(BaseModel):
    execution_id: Optional[str] = None
    evaluator_type: str  # human, automated, ai
    metric_name: str
    score: Optional[float] = None
    feedback: Optional[str] = None

class EvaluationOut(BaseModel):
    id: str
    session_id: str
    execution_id: Optional[str] = None
    evaluator_type: str
    metric_name: str
    score: Optional[float] = None
    feedback: Optional[str] = None
    created_at: datetime

class ProviderKeyIn(BaseModel):
    provider_id: str
    api_key: str
    base_url: Optional[str] = None
    temperature: Optional[float] = None
    max_tokens: Optional[int] = None
    organization_id: Optional[str] = None

class ProviderStatus(BaseModel):
    provider_id: str
    display_name: str
    has_key: bool
    base_url: Optional[str] = None
    temperature: Optional[float] = 0.7
    max_tokens: Optional[int] = 4096
    organization_id: Optional[str] = None
    available_models: List[str] = Field(default_factory=list)

from enum import Enum
from typing import Optional, Dict, Any
from pydantic import BaseModel, Field
import time

class EventType(str, Enum):
    EXECUTION_STARTED = "execution_started"
    TEXT_STREAMED = "text_streamed"
    STATUS_CHANGED = "status_changed"
    METRICS_UPDATED = "metrics_updated"
    TOOL_STARTED = "tool_started"
    TOOL_COMPLETED = "tool_completed"
    FILE_CREATED = "file_created"
    FILE_UPDATED = "file_updated"
    ERROR_OCCURRED = "error_occurred"
    EXECUTION_COMPLETED = "execution_completed"
    EXECUTION_CANCELLED = "execution_cancelled"

class ExecutionEvent(BaseModel):
    session_id: str
    execution_id: str
    column_index: int
    event_type: EventType
    timestamp: float = Field(default_factory=time.time)
    payload: Dict[str, Any] = Field(default_factory=dict)

    def to_sse(self) -> str:
        """Format as standard Server-Sent Event data block."""
        return f"event: {self.event_type.value}\ndata: {self.model_dump_json()}\n\n"

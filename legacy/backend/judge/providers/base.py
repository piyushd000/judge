from abc import ABC, abstractmethod
from typing import AsyncGenerator, Dict, Any, List, Optional
from pydantic import BaseModel

class StreamChunk(BaseModel):
    delta_text: str = ""
    input_tokens: Optional[int] = None
    output_tokens: Optional[int] = None
    finish_reason: Optional[str] = None
    error: Optional[str] = None
    tool_call: Optional[Dict[str, Any]] = None

class ModelPricing(BaseModel):
    input_per_million: float = 0.0
    output_per_million: float = 0.0

class ProviderAdapter(ABC):
    provider_id: str
    display_name: str
    default_models: List[str] = []

    @abstractmethod
    async def test_connection(self, api_key: str, base_url: Optional[str] = None) -> bool:
        """Verify API key validity against provider endpoint."""
        pass

    @abstractmethod
    async def list_models(self, api_key: str, base_url: Optional[str] = None) -> List[str]:
        """Fetch list of available models for this provider."""
        pass

    @abstractmethod
    async def stream_chat(
        self,
        model_id: str,
        messages: List[Dict[str, Any]],
        api_key: str,
        base_url: Optional[str] = None,
        temperature: float = 0.7,
        max_tokens: Optional[int] = None,
        stop_event: Optional[Any] = None
    ) -> AsyncGenerator[StreamChunk, None]:
        """Stream chat completions from provider."""
        pass

    def estimate_cost(self, model_id: str, input_tokens: int, output_tokens: int) -> float:
        """Estimate cost based on token counts."""
        # Baseline fallback pricing ($2.50 / $10.00 per M tokens)
        pricing = self.get_model_pricing(model_id)
        cost = (input_tokens * pricing.input_per_million / 1_000_000.0) + (output_tokens * pricing.output_per_million / 1_000_000.0)
        return round(cost, 6)

    def get_model_pricing(self, model_id: str) -> ModelPricing:
        return ModelPricing(input_per_million=2.50, output_per_million=10.00)

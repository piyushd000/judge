import json
import httpx
from typing import AsyncGenerator, Dict, Any, List, Optional
from judge.providers.base import ProviderAdapter, StreamChunk, ModelPricing

class CustomCompatibleAdapter(ProviderAdapter):
    provider_id = "custom"
    display_name = "Custom / Local (OpenAI-compatible)"
    default_models = ["llama3:latest", "mistral:latest", "qwen2.5:latest"]

    def get_model_pricing(self, model_id: str) -> ModelPricing:
        # Local / custom is typically free / self-hosted
        return ModelPricing(input_per_million=0.0, output_per_million=0.0)

    async def test_connection(self, api_key: str, base_url: Optional[str] = None) -> bool:
        if not base_url:
            return False
        url = base_url.rstrip("/") + "/models"
        headers = {}
        if api_key:
            headers["Authorization"] = f"Bearer {api_key}"
        try:
            async with httpx.AsyncClient(timeout=5.0) as client:
                resp = await client.get(url, headers=headers)
                return resp.status_code == 200
        except Exception:
            return False

    async def list_models(self, api_key: str, base_url: Optional[str] = None) -> List[str]:
        if not base_url:
            return self.default_models
        url = base_url.rstrip("/") + "/models"
        headers = {}
        if api_key:
            headers["Authorization"] = f"Bearer {api_key}"
        try:
            async with httpx.AsyncClient(timeout=5.0) as client:
                resp = await client.get(url, headers=headers)
                if resp.status_code == 200:
                    data = resp.json()
                    return [m["id"] for m in data.get("data", [])] or self.default_models
        except Exception:
            pass
        return self.default_models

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
        if not base_url:
            yield StreamChunk(error="Custom endpoint requires a Base URL (e.g., http://localhost:11434/v1)")
            return

        url = base_url.rstrip("/") + "/chat/completions"
        headers = {"Content-Type": "application/json"}
        if api_key:
            headers["Authorization"] = f"Bearer {api_key}"

        payload = {
            "model": model_id,
            "messages": messages,
            "temperature": temperature,
            "stream": True
        }
        if max_tokens:
            payload["max_tokens"] = max_tokens

        try:
            async with httpx.AsyncClient(timeout=120.0) as client:
                async with client.stream("POST", url, headers=headers, json=payload) as resp:
                    if resp.status_code != 200:
                        err_text = await resp.aread()
                        yield StreamChunk(error=f"Custom API error ({resp.status_code}): {err_text.decode('utf-8', errors='ignore')}")
                        return

                    async for line in resp.aiter_lines():
                        if stop_event and stop_event.is_set():
                            yield StreamChunk(finish_reason="cancelled")
                            return

                        line = line.strip()
                        if not line or not line.startswith("data: "):
                            continue
                        data_str = line[6:]
                        if data_str == "[DONE]":
                            break
                        try:
                            parsed = json.loads(data_str)
                            choices = parsed.get("choices", [])
                            if choices:
                                delta = choices[0].get("delta", {})
                                text = delta.get("content", "")
                                finish = choices[0].get("finish_reason")
                                yield StreamChunk(delta_text=text or "", finish_reason=finish)
                        except Exception:
                            continue
        except Exception as e:
            yield StreamChunk(error=f"Custom endpoint error: {str(e)}")

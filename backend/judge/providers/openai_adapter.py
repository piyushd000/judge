import json
import httpx
from typing import AsyncGenerator, Dict, Any, List, Optional
from judge.providers.base import ProviderAdapter, StreamChunk, ModelPricing

class OpenAIAdapter(ProviderAdapter):
    provider_id = "openai"
    display_name = "OpenAI"
    default_models = ["gpt-4o", "gpt-4o-mini", "o1", "o3-mini"]

    def get_model_pricing(self, model_id: str) -> ModelPricing:
        m = model_id.lower()
        if "gpt-4o-mini" in m:
            return ModelPricing(input_per_million=0.15, output_per_million=0.60)
        elif "gpt-4o" in m:
            return ModelPricing(input_per_million=2.50, output_per_million=10.00)
        elif "o1" in m:
            return ModelPricing(input_per_million=15.00, output_per_million=60.00)
        elif "o3-mini" in m:
            return ModelPricing(input_per_million=1.10, output_per_million=4.40)
        return ModelPricing(input_per_million=2.50, output_per_million=10.00)

    async def test_connection(self, api_key: str, base_url: Optional[str] = None) -> bool:
        url = (base_url or "https://api.openai.com/v1").rstrip("/") + "/models"
        headers = {"Authorization": f"Bearer {api_key}"}
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url, headers=headers)
                return resp.status_code == 200
        except Exception:
            return False

    async def list_models(self, api_key: str, base_url: Optional[str] = None) -> List[str]:
        url = (base_url or "https://api.openai.com/v1").rstrip("/") + "/models"
        headers = {"Authorization": f"Bearer {api_key}"}
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url, headers=headers)
                if resp.status_code == 200:
                    data = resp.json()
                    models = [m["id"] for m in data.get("data", []) if "gpt" in m["id"] or "o1" in m["id"] or "o3" in m["id"]]
                    return sorted(models) or self.default_models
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
        url = (base_url or "https://api.openai.com/v1").rstrip("/") + "/chat/completions"
        headers = {
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json"
        }
        payload = {
            "model": model_id,
            "messages": messages,
            "stream": True,
            "stream_options": {"include_usage": True}
        }
        if "o1" not in model_id.lower() and "o3" not in model_id.lower():
            payload["temperature"] = temperature
        if max_tokens:
            payload["max_completion_tokens"] = max_tokens

        try:
            async with httpx.AsyncClient(timeout=120.0) as client:
                async with client.stream("POST", url, headers=headers, json=payload) as resp:
                    if resp.status_code != 200:
                        err_text = await resp.aread()
                        yield StreamChunk(error=f"OpenAI error ({resp.status_code}): {err_text.decode('utf-8', errors='ignore')}")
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
                            # Check for usage
                            usage = parsed.get("usage")
                            in_toks = usage.get("prompt_tokens") if usage else None
                            out_toks = usage.get("completion_tokens") if usage else None

                            choices = parsed.get("choices", [])
                            if choices:
                                delta = choices[0].get("delta", {})
                                text = delta.get("content", "")
                                finish = choices[0].get("finish_reason")
                                if text or finish or in_toks is not None:
                                    yield StreamChunk(
                                        delta_text=text or "",
                                        input_tokens=in_toks,
                                        output_tokens=out_toks,
                                        finish_reason=finish
                                    )
                            elif in_toks is not None:
                                yield StreamChunk(input_tokens=in_toks, output_tokens=out_toks)
                        except Exception:
                            continue
        except Exception as e:
            yield StreamChunk(error=f"OpenAI connection error: {str(e)}")

import json
import httpx
from typing import AsyncGenerator, Dict, Any, List, Optional
from judge.providers.base import ProviderAdapter, StreamChunk, ModelPricing

class AnthropicAdapter(ProviderAdapter):
    provider_id = "anthropic"
    display_name = "Anthropic"
    default_models = ["claude-3-7-sonnet", "claude-3-5-sonnet-20241022", "claude-3-5-haiku", "claude-3-opus-20240229"]

    def get_model_pricing(self, model_id: str) -> ModelPricing:
        m = model_id.lower()
        if "haiku" in m:
            return ModelPricing(input_per_million=0.80, output_per_million=4.00)
        elif "sonnet" in m:
            return ModelPricing(input_per_million=3.00, output_per_million=15.00)
        elif "opus" in m:
            return ModelPricing(input_per_million=15.00, output_per_million=75.00)
        return ModelPricing(input_per_million=3.00, output_per_million=15.00)

    async def test_connection(self, api_key: str, base_url: Optional[str] = None) -> bool:
        url = (base_url or "https://api.anthropic.com/v1").rstrip("/") + "/models"
        headers = {
            "x-api-key": api_key,
            "anthropic-version": "2023-06-01"
        }
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url, headers=headers)
                return resp.status_code == 200
        except Exception:
            return False

    async def list_models(self, api_key: str, base_url: Optional[str] = None) -> List[str]:
        url = (base_url or "https://api.anthropic.com/v1").rstrip("/") + "/models"
        headers = {
            "x-api-key": api_key,
            "anthropic-version": "2023-06-01"
        }
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url, headers=headers)
                if resp.status_code == 200:
                    data = resp.json()
                    models = [m["id"] for m in data.get("data", [])]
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
        url = (base_url or "https://api.anthropic.com/v1").rstrip("/") + "/messages"
        headers = {
            "x-api-key": api_key,
            "anthropic-version": "2023-06-01",
            "content-type": "application/json"
        }
        
        # Format messages for Anthropic (extract system message if present)
        system_prompt = None
        formatted_messages = []
        for msg in messages:
            if msg.get("role") == "system":
                system_prompt = msg.get("content")
            else:
                formatted_messages.append({"role": msg.get("role", "user"), "content": msg.get("content", "")})

        if not formatted_messages:
            formatted_messages = [{"role": "user", "content": "Hello"}]

        payload: Dict[str, Any] = {
            "model": model_id,
            "messages": formatted_messages,
            "max_tokens": max_tokens or 4096,
            "temperature": temperature,
            "stream": True
        }
        if system_prompt:
            payload["system"] = system_prompt

        try:
            async with httpx.AsyncClient(timeout=120.0) as client:
                async with client.stream("POST", url, headers=headers, json=payload) as resp:
                    if resp.status_code != 200:
                        err_text = await resp.aread()
                        yield StreamChunk(error=f"Anthropic error ({resp.status_code}): {err_text.decode('utf-8', errors='ignore')}")
                        return

                    in_tokens = 0
                    out_tokens = 0
                    async for line in resp.aiter_lines():
                        if stop_event and stop_event.is_set():
                            yield StreamChunk(finish_reason="cancelled")
                            return

                        line = line.strip()
                        if not line or not line.startswith("data: "):
                            continue
                        data_str = line[6:]
                        try:
                            event_data = json.loads(data_str)
                            ev_type = event_data.get("type")
                            
                            if ev_type == "message_start":
                                usage = event_data.get("message", {}).get("usage", {})
                                in_tokens = usage.get("input_tokens", 0)
                                yield StreamChunk(input_tokens=in_tokens)

                            elif ev_type == "content_block_delta":
                                delta = event_data.get("delta", {})
                                if delta.get("type") == "text_delta":
                                    yield StreamChunk(delta_text=delta.get("text", ""))

                            elif ev_type == "message_delta":
                                usage = event_data.get("usage", {})
                                out_tokens = usage.get("output_tokens", 0)
                                stop_reason = event_data.get("delta", {}).get("stop_reason")
                                yield StreamChunk(output_tokens=out_tokens, finish_reason=stop_reason)

                            elif ev_type == "error":
                                err_msg = event_data.get("error", {}).get("message", "Unknown Anthropic error")
                                yield StreamChunk(error=err_msg)
                        except Exception:
                            continue
        except Exception as e:
            yield StreamChunk(error=f"Anthropic connection error: {str(e)}")

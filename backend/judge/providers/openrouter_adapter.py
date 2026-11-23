import json
import httpx
from typing import AsyncGenerator, Dict, Any, List, Optional
from judge.providers.base import ProviderAdapter, StreamChunk, ModelPricing

class OpenRouterAdapter(ProviderAdapter):
    provider_id = "openrouter"
    display_name = "OpenRouter"
    default_models = [
        "anthropic/claude-3.7-sonnet",
        "openai/gpt-4o",
        "google/gemini-2.0-flash-001",
        "deepseek/deepseek-r1",
        "meta-llama/llama-3.3-70b-instruct"
    ]

    async def test_connection(self, api_key: str, base_url: Optional[str] = None) -> bool:
        url = "https://openrouter.ai/api/v1/auth/key"
        headers = {"Authorization": f"Bearer {api_key}"}
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url, headers=headers)
                return resp.status_code == 200
        except Exception:
            return False

    async def list_models(self, api_key: str, base_url: Optional[str] = None) -> List[str]:
        url = "https://openrouter.ai/api/v1/models"
        headers = {"Authorization": f"Bearer {api_key}"}
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url, headers=headers)
                if resp.status_code == 200:
                    data = resp.json()
                    models = [m["id"] for m in data.get("data", [])]
                    return sorted(models[:50]) or self.default_models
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
        url = (base_url or "https://openrouter.ai/api/v1").rstrip("/") + "/chat/completions"
        headers = {
            "Authorization": f"Bearer {api_key}",
            "HTTP-Referer": "https://github.com/piyushd000/judge",
            "X-Title": "Judge AI Harness",
            "Content-Type": "application/json"
        }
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
                        yield StreamChunk(error=f"OpenRouter error ({resp.status_code}): {err_text.decode('utf-8', errors='ignore')}")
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
            yield StreamChunk(error=f"OpenRouter connection error: {str(e)}")

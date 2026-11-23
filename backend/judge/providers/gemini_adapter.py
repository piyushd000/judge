import json
import httpx
from typing import AsyncGenerator, Dict, Any, List, Optional
from judge.providers.base import ProviderAdapter, StreamChunk, ModelPricing

class GeminiAdapter(ProviderAdapter):
    provider_id = "gemini"
    display_name = "Google Gemini"
    default_models = ["gemini-2.5-pro", "gemini-2.0-flash", "gemini-1.5-pro", "gemini-1.5-flash"]

    def get_model_pricing(self, model_id: str) -> ModelPricing:
        m = model_id.lower()
        if "flash" in m:
            return ModelPricing(input_per_million=0.075, output_per_million=0.30)
        elif "2.5-pro" in m:
            return ModelPricing(input_per_million=2.50, output_per_million=10.00)
        elif "1.5-pro" in m:
            return ModelPricing(input_per_million=1.25, output_per_million=5.00)
        return ModelPricing(input_per_million=1.25, output_per_million=5.00)

    async def test_connection(self, api_key: str, base_url: Optional[str] = None) -> bool:
        url = f"https://generativelanguage.googleapis.com/v1beta/models?key={api_key}"
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url)
                return resp.status_code == 200
        except Exception:
            return False

    async def list_models(self, api_key: str, base_url: Optional[str] = None) -> List[str]:
        url = f"https://generativelanguage.googleapis.com/v1beta/models?key={api_key}"
        try:
            async with httpx.AsyncClient(timeout=10.0) as client:
                resp = await client.get(url)
                if resp.status_code == 200:
                    data = resp.json()
                    models = []
                    for m in data.get("models", []):
                        name = m.get("name", "").replace("models/", "")
                        if "gemini" in name:
                            models.append(name)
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
        clean_model = model_id.replace("models/", "")
        url = f"https://generativelanguage.googleapis.com/v1beta/models/{clean_model}:streamGenerateContent?key={api_key}&alt=sse"

        contents = []
        for msg in messages:
            role = "model" if msg.get("role") in ("assistant", "model") else "user"
            contents.append({
                "role": role,
                "parts": [{"text": msg.get("content", "")}]
            })

        payload: Dict[str, Any] = {
            "contents": contents,
            "generationConfig": {
                "temperature": temperature
            }
        }
        if max_tokens:
            payload["generationConfig"]["maxOutputTokens"] = max_tokens

        try:
            async with httpx.AsyncClient(timeout=120.0) as client:
                async with client.stream("POST", url, json=payload) as resp:
                    if resp.status_code != 200:
                        err_text = await resp.aread()
                        yield StreamChunk(error=f"Gemini error ({resp.status_code}): {err_text.decode('utf-8', errors='ignore')}")
                        return

                    async for line in resp.aiter_lines():
                        if stop_event and stop_event.is_set():
                            yield StreamChunk(finish_reason="cancelled")
                            return

                        line = line.strip()
                        if not line or not line.startswith("data: "):
                            continue
                        data_str = line[6:]
                        try:
                            parsed = json.loads(data_str)
                            usage = parsed.get("usageMetadata", {})
                            in_toks = usage.get("promptTokenCount")
                            out_toks = usage.get("candidatesTokenCount")

                            candidates = parsed.get("candidates", [])
                            if candidates:
                                cand = candidates[0]
                                finish = cand.get("finishReason")
                                parts = cand.get("content", {}).get("parts", [])
                                text = "".join(p.get("text", "") for p in parts)
                                if text or finish or in_toks is not None:
                                    yield StreamChunk(
                                        delta_text=text,
                                        input_tokens=in_toks,
                                        output_tokens=out_toks,
                                        finish_reason=finish
                                    )
                            elif in_toks is not None:
                                yield StreamChunk(input_tokens=in_toks, output_tokens=out_toks)
                        except Exception:
                            continue
        except Exception as e:
            yield StreamChunk(error=f"Gemini connection error: {str(e)}")

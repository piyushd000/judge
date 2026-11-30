from typing import List, Optional
from fastapi import APIRouter, HTTPException
from pydantic import BaseModel
from judge.models.schemas import ProviderKeyIn, ProviderStatus
from judge.security.keystore import keystore
from judge.providers.registry import registry

router = APIRouter(prefix="/api/providers", tags=["providers"])

class TestConnectionReq(BaseModel):
    provider_id: str
    api_key: Optional[str] = None
    base_url: Optional[str] = None

@router.get("", response_model=List[ProviderStatus])
async def list_providers():
    configured = keystore.list_configured_providers()
    result = []
    for adapter in registry.list_providers():
        cfg = configured.get(adapter.provider_id, {})
        has_key = cfg.get("has_key", False) or adapter.provider_id == "mock"
        base_url = cfg.get("base_url")

        # Get models (default or dynamically fetched)
        models = adapter.default_models
        result.append(ProviderStatus(
            provider_id=adapter.provider_id,
            display_name=adapter.display_name,
            has_key=has_key,
            base_url=base_url,
            temperature=cfg.get("temperature", 0.7),
            max_tokens=cfg.get("max_tokens", 4096),
            organization_id=cfg.get("organization_id"),
            available_models=models
        ))
    return result

@router.post("/key")
async def save_provider_key(key_in: ProviderKeyIn):
    adapter = registry.get(key_in.provider_id)
    if not adapter:
        raise HTTPException(status_code=400, detail=f"Unknown provider {key_in.provider_id}")
    keystore.set_key(
        key_in.provider_id,
        key_in.api_key,
        key_in.base_url,
        key_in.temperature,
        key_in.max_tokens,
        key_in.organization_id
    )
    return {"status": "saved", "provider_id": key_in.provider_id}

@router.delete("/{provider_id}")
async def remove_provider_key(provider_id: str):
    keystore.remove_key(provider_id)
    return {"status": "removed", "provider_id": provider_id}

@router.post("/test")
async def test_provider_connection(req: TestConnectionReq):
    adapter = registry.get(req.provider_id)
    if not adapter:
        raise HTTPException(status_code=400, detail=f"Unknown provider {req.provider_id}")

    api_key = req.api_key or keystore.get_key(req.provider_id) or ""
    base_url = req.base_url or keystore.get_base_url(req.provider_id)

    if not api_key and req.provider_id != "mock":
        raise HTTPException(status_code=400, detail="API key is required to test connection")

    is_connected = await adapter.test_connection(api_key, base_url)
    models = []
    if is_connected:
        models = await adapter.list_models(api_key, base_url)

    return {
        "provider_id": req.provider_id,
        "connected": is_connected,
        "models": models or adapter.default_models
    }

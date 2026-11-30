from typing import Dict, List, Optional
from judge.providers.base import ProviderAdapter
from judge.providers.openai_adapter import OpenAIAdapter
from judge.providers.anthropic_adapter import AnthropicAdapter
from judge.providers.gemini_adapter import GeminiAdapter
from judge.providers.openrouter_adapter import OpenRouterAdapter
from judge.providers.custom_adapter import CustomCompatibleAdapter
from judge.providers.mock_adapter import MockAdapter

class ProviderRegistry:
    def __init__(self):
        self._adapters: Dict[str, ProviderAdapter] = {}
        self.register(OpenAIAdapter())
        self.register(AnthropicAdapter())
        self.register(GeminiAdapter())
        self.register(OpenRouterAdapter())
        self.register(CustomCompatibleAdapter())
        self.register(MockAdapter())

    def register(self, adapter: ProviderAdapter):
        self._adapters[adapter.provider_id] = adapter

    def get(self, provider_id: str) -> Optional[ProviderAdapter]:
        return self._adapters.get(provider_id)

    def list_providers(self) -> List[ProviderAdapter]:
        return list(self._adapters.values())

registry = ProviderRegistry()

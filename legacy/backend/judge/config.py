"""Configuration management for Judge."""
from pathlib import Path
import os

BASE_DIR = Path(__file__).resolve().parent.parent.parent
DATA_DIR = Path(os.environ.get("JUDGE_DATA_DIR", BASE_DIR / "data"))
DATA_DIR.mkdir(parents=True, exist_ok=True)

DB_PATH = DATA_DIR / "judge.db"
SESSIONS_DIR = DATA_DIR / "sessions"
SESSIONS_DIR.mkdir(parents=True, exist_ok=True)
ATTACHMENTS_DIR = DATA_DIR / "attachments"
ATTACHMENTS_DIR.mkdir(parents=True, exist_ok=True)
KEYSTORE_PATH = DATA_DIR / ".keystore.enc"

DEFAULT_MODELS = [
    {"provider_id": "openai", "model_id": "gpt-4o", "display_name": "OpenAI GPT-4o"},
    {"provider_id": "anthropic", "model_id": "claude-3-7-sonnet", "display_name": "Anthropic Claude 3.7 Sonnet"},
    {"provider_id": "gemini", "model_id": "gemini-2.5-pro", "display_name": "Google Gemini 2.5 Pro"},
]

import os
import json
import base64
from pathlib import Path
from typing import Dict, Optional, Any
from cryptography.fernet import Fernet
from cryptography.hazmat.primitives import hashes
from cryptography.hazmat.primitives.kdf.pbkdf2 import PBKDF2HMAC
from judge.config import KEYSTORE_PATH, DATA_DIR

class SecureKeyStore:
    """Secure encrypted storage for API keys and provider configurations."""
    
    def __init__(self, path: Path = KEYSTORE_PATH):
        self.path = path
        self._fernet = self._init_crypto()

    def _init_crypto(self) -> Fernet:
        # Create a per-user machine key seed if not present
        salt_file = DATA_DIR / ".key_salt"
        if not salt_file.exists():
            salt = os.urandom(16)
            salt_file.write_bytes(salt)
            try:
                os.chmod(salt_file, 0o600)
            except Exception:
                pass
        else:
            salt = salt_file.read_bytes()

        # Derive a key from machine ID or fallback user token
        machine_seed = os.environ.get("JUDGE_SECRET_SEED")
        if not machine_seed:
            try:
                machine_id_file = Path("/etc/machine-id")
                if machine_id_file.exists():
                    machine_seed = machine_id_file.read_text().strip()
            except Exception:
                pass
        if not machine_seed:
            machine_seed = os.environ.get("USER", "judge_local_user") + "_default_seed"

        kdf = PBKDF2HMAC(
            algorithm=hashes.SHA256(),
            length=32,
            salt=salt,
            iterations=100000,
        )
        key = base64.urlsafe_b64encode(kdf.derive(machine_seed.encode()))
        return Fernet(key)

    def _load_data(self) -> Dict[str, Dict[str, Any]]:
        if not self.path.exists():
            return {}
        try:
            encrypted = self.path.read_bytes()
            decrypted = self._fernet.decrypt(encrypted)
            return json.loads(decrypted.decode())
        except Exception:
            return {}

    def _save_data(self, data: Dict[str, Dict[str, Any]]):
        self.path.parent.mkdir(parents=True, exist_ok=True)
        serialized = json.dumps(data).encode()
        encrypted = self._fernet.encrypt(serialized)
        self.path.write_bytes(encrypted)
        try:
            os.chmod(self.path, 0o600)
        except Exception:
            pass

    def set_key(
        self,
        provider_id: str,
        api_key: str,
        base_url: Optional[str] = None,
        temperature: Optional[float] = None,
        max_tokens: Optional[int] = None,
        organization_id: Optional[str] = None
    ):
        data = self._load_data()
        entry = data.get(provider_id, {})
        entry["api_key"] = api_key
        if base_url is not None:
            entry["base_url"] = base_url
        if temperature is not None:
            entry["temperature"] = temperature
        if max_tokens is not None:
            entry["max_tokens"] = max_tokens
        if organization_id is not None:
            entry["organization_id"] = organization_id
        entry["updated_at"] = os.times()[4]
        data[provider_id] = entry
        self._save_data(data)

    def get_key(self, provider_id: str) -> Optional[str]:
        data = self._load_data()
        entry = data.get(provider_id)
        if entry:
            return entry.get("api_key")
        # Also check environment variables as fallback (e.g. OPENAI_API_KEY)
        env_map = {
            "openai": "OPENAI_API_KEY",
            "anthropic": "ANTHROPIC_API_KEY",
            "gemini": "GEMINI_API_KEY",
            "openrouter": "OPENROUTER_API_KEY"
        }
        env_var = env_map.get(provider_id)
        if env_var and os.environ.get(env_var):
            return os.environ.get(env_var)
        return None

    def get_base_url(self, provider_id: str) -> Optional[str]:
        data = self._load_data()
        entry = data.get(provider_id)
        return entry.get("base_url") if entry else None

    def remove_key(self, provider_id: str):
        data = self._load_data()
        if provider_id in data:
            del data[provider_id]
            self._save_data(data)

    def list_configured_providers(self) -> Dict[str, Dict[str, Any]]:
        data = self._load_data()
        result = {}
        for pid, val in data.items():
            result[pid] = {
                "has_key": bool(val.get("api_key")),
                "base_url": val.get("base_url"),
                "temperature": val.get("temperature", 0.7),
                "max_tokens": val.get("max_tokens", 4096),
                "organization_id": val.get("organization_id")
            }
        # Check env vars
        env_map = {
            "openai": "OPENAI_API_KEY",
            "anthropic": "ANTHROPIC_API_KEY",
            "gemini": "GEMINI_API_KEY",
            "openrouter": "OPENROUTER_API_KEY"
        }
        for pid, env_var in env_map.items():
            if pid not in result and os.environ.get(env_var):
                result[pid] = {"has_key": True, "base_url": None}
        return result

keystore = SecureKeyStore()

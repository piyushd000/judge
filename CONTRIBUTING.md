# Contributing to Judge

Thank you for your interest in contributing to **Judge**! Judge is an open-source, cross-platform desktop AI evaluation and orchestration harness.

## Development Setup

### Prerequisites
- **Python 3.10+** (with `uv` or `pip`)
- **Node.js 18+** and `npm`

### Quickstart
1. Clone the repository:
   ```bash
   git clone https://github.com/piyushd000/judge.git
   cd judge
   ```
2. Set up backend virtual environment:
   ```bash
   uv venv .venv
   source .venv/bin/activate
   uv pip install -r requirements.txt
   ```
3. Set up frontend dependencies:
   ```bash
   cd frontend
   npm install
   cd ..
   ```
4. Start development mode:
   ```bash
   ./scripts/dev.sh
   # or
   python run.py
   ```

### Running Tests
```bash
# Run backend pytest suite
PYTHONPATH=backend .venv/bin/pytest tests/backend/ -v

# Run frontend build check
cd frontend && npm run build
```

## Adding New AI Providers
To add a new provider adapter:
1. Subclass `ProviderAdapter` in `backend/judge/providers/`.
2. Implement `test_connection`, `list_models`, and `stream_chat`.
3. Register the adapter in `backend/judge/providers/registry.py`.
4. Add unit tests in `tests/backend/`.

## License
By contributing to Judge, you agree that your contributions will be licensed under the **Mozilla Public License 2.0 (MPL-2.0)**.

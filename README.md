<div align="center">

# ⚖️ Judge AI Benchmark

**There are many AI models, and you don't know which one is best for your task — that's where you use Judge AI Benchmark.**

</div>

---

## Why Judge AI Benchmark?

Choosing an AI model shouldn't rely on generic marketing leaderboards. Every task—coding, reasoning, math, or structured output—behaves differently depending on the model, quantization, and latency/cost budget. **Judge AI Benchmark** lets you test models side-by-side on *your* prompts and standardized suites, backed by deterministic verifiers and human approval.

---

## How to Use It

1. **Start the Backend & Frontend**:
   ```bash
   # Terminal 1 — Go Backend
   cd backend-go && go run .

   # Terminal 2 — React Frontend
   cd frontend && npm install && npm run dev
   ```
2. **Open `http://localhost:5173/`**.
3. **Configure Models**: Open **Settings** from the sidebar to add API keys (OpenAI, Anthropic, Gemini, OpenRouter) or paste a Hugging Face / GGUF URL to download and run a model locally via `llama-server`.
4. **Compare Side-by-Side**: Enter a prompt and watch 3 models stream their answers simultaneously, then rank/approve the winner.
5. **Run Automated Benchmarks**: Click **Benchmark**, pick `Quick`, `Standard`, `Frontier`, or a **Custom Suite**, set your **Target Score (%)** and **Max Cost ($)**, and export the full HTML or Markdown report.

---

## Screenshots

### Main Benchmarker View
![Main Benchmarker View](docs/screenshots/main-view.png)

### 3-Model Side-by-Side Comparison
![3-Model Comparison](docs/screenshots/three-models.png)

### Benchmark Suite Modal
![Benchmark Modal](docs/screenshots/benchmark-modal.png)

### Settings & Local Model Downloads
![Settings Modal](docs/screenshots/settings-modal.png)

---

## How to Contribute

Contributions are welcome!
1. Fork the repository and create a feature branch (`git checkout -b feat/your-feature`).
2. Make your changes and verify both builds pass:
   - `cd backend-go && go build ./...`
   - `cd frontend && npm run build`
3. Open a Pull Request describing what you changed and why. See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

---

## Contact

Have questions, feedback, or ideas? Reach out at **piyushdas000@gmail.com**.

---

## License
MPL-2.0 — see [LICENSE](LICENSE).

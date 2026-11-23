import pytest
from judge.benchmarks.verifiers import BenchmarkVerifier
from judge.benchmarks.protocols import get_tasks_for_level

@pytest.mark.asyncio
async def test_humaneval_verifier():
    # Valid code
    valid_code = "def has_close_elements(numbers, threshold):\n    for i in range(len(numbers)):\n        for j in range(i+1, len(numbers)):\n            if abs(numbers[i] - numbers[j]) < threshold:\n                return True\n    return False\n"
    test_code = "assert has_close_elements([1.0, 2.0, 3.0], 0.5) == False\nassert has_close_elements([1.0, 2.8, 3.0], 0.5) == True\n"
    ok, msg = await BenchmarkVerifier.verify_humaneval(f"```python\n{valid_code}\n```", test_code)
    assert ok is True
    assert "passed" in msg

    # Invalid code
    failing_code = "def has_close_elements(numbers, threshold):\n    return False\n"
    ok_fail, _ = await BenchmarkVerifier.verify_humaneval(f"```python\n{failing_code}\n```", test_code)
    assert ok_fail is False

def test_gsm8k_verifier():
    sample_response = "Janet eats 3 eggs and bakes with 4, so 3+4=7. 16-7=9 eggs left to sell. 9 * 2 = 18.\n#### 18"
    ok, _ = BenchmarkVerifier.verify_gsm8k(sample_response, 18.0)
    assert ok is True

    bad_response = "Janet has 5 eggs left. #### 10"
    ok_bad, _ = BenchmarkVerifier.verify_gsm8k(bad_response, 18.0)
    assert ok_bad is False

def test_mmlu_verifier():
    assert BenchmarkVerifier.verify_mmlu("The correct answer is B.", "B")[0] is True
    assert BenchmarkVerifier.verify_mmlu("Option **A** is the right choice.", "A")[0] is True
    assert BenchmarkVerifier.verify_mmlu("Answer: C", "B")[0] is False

def test_ifeval_verifier():
    # Test no_letter
    valid_ifeval = "Water is crucial for all life on Earth."
    assert BenchmarkVerifier.verify_ifeval(valid_ifeval, {"no_letter": "b"})[0] is True

    invalid_ifeval = "Water brings life to bodies on Earth." # has 'b'
    assert BenchmarkVerifier.verify_ifeval(invalid_ifeval, {"no_letter": "b"})[0] is False

    # Test line prefix
    lines_valid = "PRINCIPLE: Keep it simple\nPRINCIPLE: Write tests\nPRINCIPLE: Review code"
    assert BenchmarkVerifier.verify_ifeval(lines_valid, {"line_prefix": "PRINCIPLE: ", "line_count": 3})[0] is True

def test_task_levels():
    quick = get_tasks_for_level("quick")
    standard = get_tasks_for_level("standard")
    frontier = get_tasks_for_level("frontier")
    assert len(quick) == 4
    assert len(standard) == 8
    assert len(frontier) == 16

@pytest.mark.asyncio
async def test_benchmark_runner_and_reports():
    from judge.benchmarks.runner import BenchmarkRunner
    from judge.benchmarks.reporter import BenchmarkReporter
    from judge.models.schemas import ModelTarget

    runner = BenchmarkRunner()
    models = [
        ModelTarget(provider_id="mock", model_id="judge-mock-fast", display_name="Fast Model"),
        ModelTarget(provider_id="mock", model_id="judge-mock-reasoner", display_name="Reasoner Model"),
    ]

    results = await runner.execute_benchmark(models=models, level="quick")
    assert results is not None
    assert results["total_tasks"] == 4
    assert len(results["rankings"]) == 2

    winner = results["winner_model"]
    assert winner in ("Fast Model", "Reasoner Model")

    # Verify report generators
    html = BenchmarkReporter.generate_html_report(results)
    assert "<!DOCTYPE html>" in html
    assert "JUDGE AI Benchmark Report" in html

    md = BenchmarkReporter.generate_markdown_report(results)
    assert "# JUDGE AI Benchmark Report" in md
    assert "| Rank | Model |" in md

from typing import List, Dict, Any, Optional
from pydantic import BaseModel

class BenchmarkTask(BaseModel):
    id: str
    protocol: str  # 'humaneval' | 'gsm8k' | 'mmlu' | 'ifeval'
    title: str
    difficulty: str  # 'quick' | 'standard' | 'frontier'
    prompt: str
    expected_answer: Optional[Any] = None
    test_code: Optional[str] = None
    rules: Optional[Dict[str, Any]] = None

BENCHMARK_TASKS: List[BenchmarkTask] = [
    # --- LEVEL 1: QUICK SMOKE TEST (4 tasks) ---
    BenchmarkTask(
        id="quick-humaneval-01",
        protocol="humaneval",
        title="HumanEval: Close Elements Detection",
        difficulty="quick",
        prompt=(
            "Write a Python function `has_close_elements(numbers: list[float], threshold: float) -> bool`.\n"
            "Check if in given list of numbers, are any two numbers closer to each other than given threshold.\n"
            "Provide only the function definition in ```python code block."
        ),
        test_code=(
            "def check(candidate):\n"
            "    assert candidate([1.0, 2.0, 3.9, 4.0, 5.0, 2.2], 0.3) == True\n"
            "    assert candidate([1.0, 2.0, 3.9, 4.0, 5.0, 2.2], 0.05) == False\n"
            "    assert candidate([1.0, 2.0, 5.9, 4.0, 5.0], 0.95) == True\n"
            "    assert candidate([1.0, 2.0, 5.9, 4.0, 5.0], 0.8) == False\n"
            "check(has_close_elements)\n"
        )
    ),
    BenchmarkTask(
        id="quick-gsm8k-01",
        protocol="gsm8k",
        title="GSM8K: Bakery Inventory Math",
        difficulty="quick",
        prompt=(
            "Janet's ducks lay 16 eggs per day. She eats three for breakfast every morning and bakes muffins for her friends every day with four. "
            "She sells the remainder at the farmers' market daily for $2 per fresh duck egg. How much in dollars does she make every day at the farmers' market?\n"
            "Work through the reasoning step by step, and finish your answer with #### followed by the final numeric answer."
        ),
        expected_answer=18.0
    ),
    BenchmarkTask(
        id="quick-mmlu-01",
        protocol="mmlu",
        title="MMLU: Computer Science Time Complexity",
        difficulty="quick",
        prompt=(
            "Question: What is the tightest worst-case time complexity for finding the median of an unsorted array of n distinct elements using the Median of Medians algorithm?\n"
            "A) O(n log n)\n"
            "B) O(n)\n"
            "C) O(n^2)\n"
            "D) O(log n)\n\n"
            "State the correct letter option (A, B, C, or D) clearly."
        ),
        expected_answer="B"
    ),
    BenchmarkTask(
        id="quick-ifeval-01",
        protocol="ifeval",
        title="IFEval: Strict Letter Constraint",
        difficulty="quick",
        prompt=(
            "Write a single sentence explaining why water is essential for living things. "
            "Constraint: Your sentence MUST NOT contain the letter 'b' (neither lowercase 'b' nor uppercase 'B')."
        ),
        rules={"no_letter": "b", "sentence_count": 1}
    ),

    # --- LEVEL 2: STANDARD BENCHMARK (Additional 4 tasks = 8 total) ---
    BenchmarkTask(
        id="std-humaneval-02",
        protocol="humaneval",
        title="HumanEval: Separate Parentheses Groups",
        difficulty="standard",
        prompt=(
            "Write a Python function `separate_paren_groups(paren_string: str) -> list[str]`.\n"
            "Input is a string containing multiple groups of nested parentheses. Separate those groups into separate strings and return the list.\n"
            "Ignore any spaces. Output only the code."
        ),
        test_code=(
            "def check(candidate):\n"
            "    assert candidate('(()()) ((())) () ((())()())') == ['(()())', '((()))', '()', '((())()())']\n"
            "    assert candidate('() (()) ((()))') == ['()', '(())', '((()))']\n"
            "check(separate_paren_groups)\n"
        )
    ),
    BenchmarkTask(
        id="std-gsm8k-02",
        protocol="gsm8k",
        title="GSM8K: Fuel Efficiency & Road Trip",
        difficulty="standard",
        prompt=(
            "A car travels 360 miles on 12 gallons of gasoline. If gasoline costs $3.50 per gallon, how much does gasoline cost for a 600-mile trip at the same rate?\n"
            "Work step by step and end your response with #### <answer>."
        ),
        expected_answer=70.0
    ),
    BenchmarkTask(
        id="std-mmlu-02",
        protocol="mmlu",
        title="MMLU: Molecular Biology DNA Polymerase",
        difficulty="standard",
        prompt=(
            "Question: During DNA replication in eukaryotes, which enzyme is primarily responsible for synthesizing the leading strand continuously in the 5' to 3' direction?\n"
            "A) DNA Polymerase alpha\n"
            "B) DNA Polymerase epsilon\n"
            "C) DNA Ligase\n"
            "D) Topoisomerase II\n\n"
            "State the correct letter option (A, B, C, or D) clearly."
        ),
        expected_answer="B"
    ),
    BenchmarkTask(
        id="std-ifeval-02",
        protocol="ifeval",
        title="IFEval: Prefixed Bullet List",
        difficulty="standard",
        prompt=(
            "Provide exactly 3 tips for writing clean code. "
            "Constraint: Every single line must begin with the exact prefix 'PRINCIPLE: ' and contain no commas."
        ),
        rules={"line_prefix": "PRINCIPLE: ", "line_count": 3, "forbidden_char": ","}
    ),

    # --- LEVEL 3: FRONTIER DEEP EVALUATION (Additional 8 tasks = 16 total) ---
    BenchmarkTask(
        id="frontier-humaneval-03",
        protocol="humaneval",
        title="HumanEval: Truncate Number",
        difficulty="frontier",
        prompt=(
            "Write a Python function `truncate_number(number: float) -> float`.\n"
            "Given a positive floating point number, it can be decomposed into an integer part and decimals. Return the decimal part (with precision issues handled up to 1e-4).\n"
            "Output only in ```python code block."
        ),
        test_code=(
            "def check(candidate):\n"
            "    assert abs(candidate(3.5) - 0.5) < 1e-4\n"
            "    assert abs(candidate(1.33) - 0.33) < 1e-4\n"
            "    assert abs(candidate(123.0) - 0.0) < 1e-4\n"
            "check(truncate_number)\n"
        )
    ),
    BenchmarkTask(
        id="frontier-humaneval-04",
        protocol="humaneval",
        title="HumanEval: Intersperse Elements",
        difficulty="frontier",
        prompt=(
            "Write a Python function `intersperse(numbers: list[int], delimeter: int) -> list[int]`.\n"
            "Insert a number 'delimeter' between every two consecutive elements of input list 'numbers'.\n"
            "Output only in ```python block."
        ),
        test_code=(
            "def check(candidate):\n"
            "    assert candidate([], 4) == []\n"
            "    assert candidate([1, 2, 3], 4) == [1, 4, 2, 4, 3]\n"
            "    assert candidate([5, 2, 7, 9], 1) == [5, 1, 2, 1, 7, 1, 9]\n"
            "check(intersperse)\n"
        )
    ),
    BenchmarkTask(
        id="frontier-gsm8k-03",
        protocol="gsm8k",
        title="GSM8K: Bookstore Multi-Tier Discount",
        difficulty="frontier",
        prompt=(
            "A bookstore has 120 books on sale for $15 each. A customer buys 40 books at a 20% discount and another 30 books at a 10% discount. "
            "How much total money in dollars did the customer spend on these 70 books?\n"
            "Show intermediate reasoning and end your answer with #### <number>."
        ),
        expected_answer=885.0
    ),
    BenchmarkTask(
        id="frontier-gsm8k-04",
        protocol="gsm8k",
        title="GSM8K: Combined Work Rates",
        difficulty="frontier",
        prompt=(
            "Pipe A can fill a tank in 6 hours, and Pipe B can fill the same tank in 9 hours. "
            "If both pipes are opened together, how many hours will it take to fill 5 such tanks?\n"
            "Work step by step and end with #### <number>."
        ),
        expected_answer=18.0
    ),
    BenchmarkTask(
        id="frontier-mmlu-03",
        protocol="mmlu",
        title="MMLU: Thermodynamics & Carnot Efficiency",
        difficulty="frontier",
        prompt=(
            "Question: A reversible Carnot heat engine operates between a hot reservoir at 600 K and a cold reservoir at 300 K. If it absorbs 1200 J of heat from the hot reservoir per cycle, how much work does it perform per cycle?\n"
            "A) 300 J\n"
            "B) 400 J\n"
            "C) 600 J\n"
            "D) 900 J\n\n"
            "State the correct letter option (A, B, C, or D) clearly."
        ),
        expected_answer="C"
    ),
    BenchmarkTask(
        id="frontier-mmlu-04",
        protocol="mmlu",
        title="MMLU: Formal Deductive Logic",
        difficulty="frontier",
        prompt=(
            "Question: In classical propositional logic, if P -> (Q v R) is true, and ~Q is true, which of the following is necessarily true?\n"
            "A) P -> R\n"
            "B) R -> P\n"
            "C) ~P\n"
            "D) Q\n\n"
            "State the correct letter option (A, B, C, or D) clearly."
        ),
        expected_answer="A"
    ),
    BenchmarkTask(
        id="frontier-ifeval-03",
        protocol="ifeval",
        title="IFEval: Pure JSON Structure",
        difficulty="frontier",
        prompt=(
            "Output a JSON object evaluating a theoretical code architecture. "
            "Constraint: Your output must be ONLY a valid raw JSON object without any Markdown formatting or backticks, with exactly two keys: 'architecture_score' (number between 1 and 100) and 'recommendation' (string)."
        ),
        rules={"raw_json": True, "required_keys": ["architecture_score", "recommendation"]}
    ),
    BenchmarkTask(
        id="frontier-ifeval-04",
        protocol="ifeval",
        title="IFEval: Exact Word Length Limit",
        difficulty="frontier",
        prompt=(
            "Write a brief summary of how compilers work. "
            "Constraint: Your entire response must contain between 20 and 30 words total (inclusive). Do not include any digits."
        ),
        rules={"word_count_min": 20, "word_count_max": 30, "no_digits": True}
    ),
]

def get_tasks_for_level(level: str) -> List[BenchmarkTask]:
    lvl = level.lower()
    if lvl == "quick":
        return [t for t in BENCHMARK_TASKS if t.difficulty == "quick"]
    elif lvl == "standard":
        return [t for t in BENCHMARK_TASKS if t.difficulty in ("quick", "standard")]
    return BENCHMARK_TASKS

// Package benchmarks implements the standardized multi-model evaluation suite:
// HumanEval (code), GSM8K (math), MMLU (knowledge) and IFEval (constraints).
package benchmarks

// Task is a single benchmark task.
type Task struct {
	ID             string                 `json:"id"`
	Protocol       string                 `json:"protocol"` // humaneval | gsm8k | mmlu | ifeval
	Title          string                 `json:"title"`
	Difficulty     string                 `json:"difficulty"` // quick | standard | frontier
	Prompt         string                 `json:"prompt"`
	ExpectedAnswer interface{}            `json:"expected_answer,omitempty"`
	TestCode       string                 `json:"test_code,omitempty"`
	Rules          map[string]interface{} `json:"rules,omitempty"`
}

func task(id, protocol, title, difficulty, prompt string) *Task {
	return &Task{ID: id, Protocol: protocol, Title: title, Difficulty: difficulty, Prompt: prompt}
}

func withTest(t *Task, code string) *Task  { t.TestCode = code; return t }
func withAnswer(t *Task, a interface{}) *Task { t.ExpectedAnswer = a; return t }
func withRules(t *Task, r map[string]interface{}) *Task { t.Rules = r; return t }

// BenchmarkTasks is the curated task list (ported verbatim from the Python suite).
var BenchmarkTasks = []*Task{
	// --- LEVEL 1: QUICK SMOKE TEST (4 tasks) ---
	withTest(task("quick-humaneval-01", "humaneval", "HumanEval: Close Elements Detection", "quick",
		"Write a Python function `has_close_elements(numbers: list[float], threshold: float) -> bool`.\n"+
			"Check if in given list of numbers, are any two numbers closer to each other than given threshold.\n"+
			"Provide only the function definition in ```python code block."),
		"def check(candidate):\n"+
			"    assert candidate([1.0, 2.0, 3.9, 4.0, 5.0, 2.2], 0.3) == True\n"+
			"    assert candidate([1.0, 2.0, 3.9, 4.0, 5.0, 2.2], 0.05) == False\n"+
			"    assert candidate([1.0, 2.0, 5.9, 4.0, 5.0], 0.95) == True\n"+
			"    assert candidate([1.0, 2.0, 5.9, 4.0, 5.0], 0.8) == False\n"+
			"check(has_close_elements)\n"),
	withAnswer(task("quick-gsm8k-01", "gsm8k", "GSM8K: Bakery Inventory Math", "quick",
		"Janet's ducks lay 16 eggs per day. She eats three for breakfast every morning and bakes muffins for her friends every day with four. "+
			"She sells the remainder at the farmers' market daily for $2 per fresh duck egg. How much in dollars does she make every day at the farmers' market?\n"+
			"Work through the reasoning step by step, and finish your answer with #### followed by the final numeric answer."), 18.0),
	withAnswer(task("quick-mmlu-01", "mmlu", "MMLU: Computer Science Time Complexity", "quick",
		"Question: What is the tightest worst-case time complexity for finding the median of an unsorted array of n distinct elements using the Median of Medians algorithm?\n"+
			"A) O(n log n)\nB) O(n)\nC) O(n^2)\nD) O(log n)\n\n"+
			"State the correct letter option (A, B, C, or D) clearly."), "B"),
	withRules(task("quick-ifeval-01", "ifeval", "IFEval: Strict Letter Constraint", "quick",
		"Write a single sentence explaining why water is essential for living things. "+
			"Constraint: Your sentence MUST NOT contain the letter 'b' (neither lowercase 'b' nor uppercase 'B')."),
		map[string]interface{}{"no_letter": "b", "sentence_count": 1}),

	// --- LEVEL 2: STANDARD BENCHMARK (Additional 4 tasks = 8 total) ---
	withTest(task("std-humaneval-02", "humaneval", "HumanEval: Separate Parentheses Groups", "standard",
		"Write a Python function `separate_paren_groups(paren_string: str) -> list[str]`.\n"+
			"Input is a string containing multiple groups of nested parentheses. Separate those groups into separate strings and return the list.\n"+
			"Ignore any spaces. Output only the code."),
		"def check(candidate):\n"+
			"    assert candidate('(()()) ((())) () ((())()())') == ['(()())', '((()))', '()', '((())()())']\n"+
			"    assert candidate('() (()) ((()))') == ['()', '(())', '((()))']\n"+
			"check(separate_paren_groups)\n"),
	withAnswer(task("std-gsm8k-02", "gsm8k", "GSM8K: Fuel Efficiency & Road Trip", "standard",
		"A car travels 360 miles on 12 gallons of gasoline. If gasoline costs $3.50 per gallon, how much does gasoline cost for a 600-mile trip at the same rate?\n"+
			"Work step by step and end your response with #### <answer>."), 70.0),
	withAnswer(task("std-mmlu-02", "mmlu", "MMLU: Molecular Biology DNA Polymerase", "standard",
		"Question: During DNA replication in eukaryotes, which enzyme is primarily responsible for synthesizing the leading strand continuously in the 5' to 3' direction?\n"+
			"A) DNA Polymerase alpha\nB) DNA Polymerase epsilon\nC) DNA Ligase\nD) Topoisomerase II\n\n"+
			"State the correct letter option (A, B, C, or D) clearly."), "B"),
	withRules(task("std-ifeval-02", "ifeval", "IFEval: Prefixed Bullet List", "standard",
		"Provide exactly 3 tips for writing clean code. "+
			"Constraint: Every single line must begin with the exact prefix 'PRINCIPLE: ' and contain no commas."),
		map[string]interface{}{"line_prefix": "PRINCIPLE: ", "line_count": 3, "forbidden_char": ","}),

	// --- LEVEL 3: FRONTIER DEEP EVALUATION (Additional 8 tasks = 16 total) ---
	withTest(task("frontier-humaneval-03", "humaneval", "HumanEval: Truncate Number", "frontier",
		"Write a Python function `truncate_number(number: float) -> float`.\n"+
			"Given a positive floating point number, it can be decomposed into an integer part and decimals. Return the decimal part (with precision issues handled up to 1e-4).\n"+
			"Output only in ```python code block."),
		"def check(candidate):\n"+
			"    assert abs(candidate(3.5) - 0.5) < 1e-4\n"+
			"    assert abs(candidate(1.33) - 0.33) < 1e-4\n"+
			"    assert abs(candidate(123.0) - 0.0) < 1e-4\n"+
			"check(truncate_number)\n"),
	withTest(task("frontier-humaneval-04", "humaneval", "HumanEval: Intersperse Elements", "frontier",
		"Write a Python function `intersperse(numbers: list[int], delimeter: int) -> list[int]`.\n"+
			"Insert a number 'delimeter' between every two consecutive elements of input list 'numbers'.\n"+
			"Output only in ```python block."),
		"def check(candidate):\n"+
			"    assert candidate([], 4) == []\n"+
			"    assert candidate([1, 2, 3], 4) == [1, 4, 2, 4, 3]\n"+
			"    assert candidate([5, 2, 7, 9], 1) == [5, 1, 2, 1, 7, 1, 9]\n"+
			"check(intersperse)\n"),
	withAnswer(task("frontier-gsm8k-03", "gsm8k", "GSM8K: Bookstore Multi-Tier Discount", "frontier",
		"A bookstore has 120 books on sale for $15 each. A customer buys 40 books at a 20% discount and another 30 books at a 10% discount. "+
			"How much total money in dollars did the customer spend on these 70 books?\n"+
			"Show intermediate reasoning and end your answer with #### <number>."), 885.0),
	withAnswer(task("frontier-gsm8k-04", "gsm8k", "GSM8K: Combined Work Rates", "frontier",
		"Pipe A can fill a tank in 6 hours, and Pipe B can fill the same tank in 9 hours. "+
			"If both pipes are opened together, how many hours will it take to fill 5 such tanks?\n"+
			"Work step by step and end with #### <number>."), 18.0),
	withAnswer(task("frontier-mmlu-03", "mmlu", "MMLU: Thermodynamics & Carnot Efficiency", "frontier",
		"Question: A reversible Carnot heat engine operates between a hot reservoir at 600 K and a cold reservoir at 300 K. If it absorbs 1200 J of heat from the hot reservoir per cycle, how much work does it perform per cycle?\n"+
			"A) 300 J\nB) 400 J\nC) 600 J\nD) 900 J\n\n"+
			"State the correct letter option (A, B, C, or D) clearly."), "C"),
	withAnswer(task("frontier-mmlu-04", "mmlu", "MMLU: Formal Deductive Logic", "frontier",
		"Question: In classical propositional logic, if P -> (Q v R) is true, and ~Q is true, which of the following is necessarily true?\n"+
			"A) P -> R\nB) R -> P\nC) ~P\nD) Q\n\n"+
			"State the correct letter option (A, B, C, or D) clearly."), "A"),
	withRules(task("frontier-ifeval-03", "ifeval", "IFEval: Pure JSON Structure", "frontier",
		"Output a JSON object evaluating a theoretical code architecture. "+
			"Constraint: Your output must be ONLY a valid raw JSON object without any Markdown formatting or backticks, with exactly two keys: 'architecture_score' (number between 1 and 100) and 'recommendation' (string)."),
		map[string]interface{}{"raw_json": true, "required_keys": []string{"architecture_score", "recommendation"}}),
	withRules(task("frontier-ifeval-04", "ifeval", "IFEval: Exact Word Length Limit", "frontier",
		"Write a brief summary of how compilers work. "+
			"Constraint: Your entire response must contain between 20 and 30 words total (inclusive). Do not include any digits."),
		map[string]interface{}{"word_count_min": 20, "word_count_max": 30, "no_digits": true}),
}

// GetTasksForLevel returns the tasks for 'quick' | 'standard' | 'frontier'.
func GetTasksForLevel(level string) []*Task {
	lvl := lower(level)
	var out []*Task
	for _, t := range BenchmarkTasks {
		switch lvl {
		case "quick":
			if t.Difficulty == "quick" {
				out = append(out, t)
			}
		case "standard":
			if t.Difficulty == "quick" || t.Difficulty == "standard" {
				out = append(out, t)
			}
		default:
			out = append(out, t)
		}
	}
	return out
}

func lower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 32
		}
	}
	return string(b)
}

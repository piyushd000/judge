package benchmarks

import (
	"strings"
	"testing"
)

// A candidate calling sys.exit(0) must never be graded as PASS.
func TestHumanEvalRejectsExit0(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyHumanEval("```python\nimport sys\nsys.exit(0)\n```",
		"def check(candidate):\n    assert candidate(1) == 2\n")
	if ok {
		t.Fatalf("sys.exit(0) must not pass: %s", proof)
	}
}

// A correct solution must pass.
func TestHumanEvalGoodSolution(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyHumanEval("```python\ndef add(a, b):\n    return a + b\n```",
		"def check(candidate):\n    assert candidate(2, 3) == 5\ncheck(add)\n")
	if !ok {
		t.Fatalf("expected pass, got: %s", proof)
	}
}

// The last explicit answer must win over a restated option list.
func TestMMLULastAnswerWins(t *testing.T) {
	v := Verifier{}
	text := "Options: A) Paris\nB) London\nC) Berlin\nD) Madrid\n\nThe correct answer is C."
	ok, proof := v.VerifyMMLU(text, "C")
	if !ok {
		t.Fatalf("expected C, got: %s", proof)
	}
	if ok, _ := v.VerifyMMLU(text, "A"); ok {
		t.Fatalf("A must fail when the final answer is C")
	}
}

// required_keys stored as []string (built in Go) must be enforced.
func TestIFEvalRequiredKeys(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyIFEval(`{"architecture_score": 80}`,
		map[string]interface{}{"raw_json": true, "required_keys": []string{"architecture_score", "recommendation"}})
	if ok {
		t.Fatalf("missing required key must fail: %s", proof)
	}
	ok, _ = v.VerifyIFEval(`{"architecture_score": 80, "recommendation": "ship it"}`,
		map[string]interface{}{"raw_json": true, "required_keys": []string{"architecture_score", "recommendation"}})
	if !ok {
		t.Fatalf("valid JSON with both keys must pass")
	}
}

// A distractor mentioned after the answer must not flip the grade.
func TestMMLUDistractorAfterAnswer(t *testing.T) {
	v := Verifier{}
	text := "The correct answer is C. Option A is incorrect because the values differ."
	ok, proof := v.VerifyMMLU(text, "C")
	if !ok {
		t.Fatalf("expected C, got: %s", proof)
	}
	if ok, _ := v.VerifyMMLU(text, "A"); ok {
		t.Fatalf("A must fail when the final answer is C")
	}
}

// Vertical option lists must not hijack the grade.
func TestMMLUOptionListAndAnswer(t *testing.T) {
	v := Verifier{}
	text := "A\nB\nC\nD\nThe answer is Option C"
	ok, proof := v.VerifyMMLU(text, "C")
	if !ok {
		t.Fatalf("expected C for vertical option list, got: %s", proof)
	}
}

// Lowercase "a" after "answer is" must not be captured as option A.
func TestMMLULowercaseNotCaptured(t *testing.T) {
	v := Verifier{}
	_, proof := v.VerifyMMLU("The answer is a direct consequence of the premises", "A")
	if !strings.Contains(proof, "Could not determine") {
		t.Fatalf("lowercase 'a' must not match option A: %s", proof)
	}
}

// Word counts use whitespace splitting (contractions count as one word).
func TestIFEvalWordCountWhitespace(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyIFEval("don't stop, we're holding on", map[string]interface{}{"word_count_min": 5, "word_count_max": 5})
	if !ok {
		t.Fatalf("expected 5 whitespace words, got: %s", proof)
	}
}

// "Answer: (C)" must be graded.
func TestMMLUParenthesizedAnswer(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyMMLU("Answer: (C)", "C")
	if !ok {
		t.Fatalf("expected C for parenthesized answer, got: %s", proof)
	}
}

// ```py fenced code must be extracted without the language tag.
func TestHumanEvalPyFence(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyHumanEval("```py\ndef add(a, b):\n    return a + b\n```",
		"def check(candidate):\n    assert candidate(1, 2) == 3\ncheck(add)\n")
	if !ok {
		t.Fatalf("expected pass for py-fenced code, got: %s", proof)
	}
}

// The LAST #### marker wins when a model repeats the answer.
func TestGSM8KLastHashWins(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyGSM8K("#### 18\nWait, rechecking: #### 36", 36)
	if !ok {
		t.Fatalf("expected last #### (36), got: %s", proof)
	}
}

// Bolded label + bare letter must grade.
func TestMMLUBoldLabel(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyMMLU("**Answer:** C", "C")
	if !ok {
		t.Fatalf("expected C for bold label, got: %s", proof)
	}
}

// A trailing usage snippet must not replace the solution block.
func TestHumanEvalUsageSnippet(t *testing.T) {
	v := Verifier{}
	text := "```python\ndef add(a, b):\n    return a + b\n```\nUsage:\n```python\nfrom solution import add\n```"
	ok, proof := v.VerifyHumanEval(text, "def check(candidate):\n    assert candidate(2, 3) == 5\ncheck(add)\n")
	if !ok {
		t.Fatalf("expected pass using the solution block, got: %s", proof)
	}
}

// "The answer is not A, but C." must grade C.
func TestMMLUAnswerWithNegation(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyMMLU("The answer is not A, but C.", "C")
	if !ok {
		t.Fatalf("expected C with negated distractor, got: %s", proof)
	}
}

// raise SystemExit(0) is rejected by the static filter.
func TestHumanEvalRejectsRaiseSystemExit(t *testing.T) {
	v := Verifier{}
	ok, _ := v.VerifyHumanEval("```python\nraise SystemExit(0)\n```", "def check(candidate):\n    assert False\n")
	if ok {
		t.Fatalf("raise SystemExit(0) must not pass")
	}
}

// os.popen-based sentinel leaks are rejected by the static filter.
func TestHumanEvalRejectsPopen(t *testing.T) {
	v := Verifier{}
	ok, _ := v.VerifyHumanEval("```python\nimport os\nos.popen('cat solution_test.py').read()\n```",
		"def check(candidate):\n    assert False\n")
	if ok {
		t.Fatalf("os.popen bypass must not pass")
	}
}

// iifeval sentence_count must still work.
func TestIFEvalSentenceCount(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyIFEval("One sentence. Two sentences.", map[string]interface{}{"sentence_count": 2})
	if !ok {
		t.Fatalf("expected 2 sentences to pass: %s", proof)
	}
}

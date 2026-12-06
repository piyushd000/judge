package benchmarks

import "testing"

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

// iifeval sentence_count must still work.
func TestIFEvalSentenceCount(t *testing.T) {
	v := Verifier{}
	ok, proof := v.VerifyIFEval("One sentence. Two sentences.", map[string]interface{}{"sentence_count": 2})
	if !ok {
		t.Fatalf("expected 2 sentences to pass: %s", proof)
	}
}

package benchmarks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Verifier provides deterministic, programmatic verification for benchmark tasks.
type Verifier struct{}

var codeBlockRe = regexp.MustCompile("(?s)```(?:python)?\\s*(.*?)\\s*```")
var gsm8kHashRe = regexp.MustCompile(`####\s*([$]?\s*[-+]?[0-9,]*\.?[0-9]+)`)
var numberRe = regexp.MustCompile(`[-+]?[0-9,]*\.?[0-9]+`)
var wordRe = regexp.MustCompile(`\b\w+\b`)
var digitRe = regexp.MustCompile(`\d`)
var mmluPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(?:answer|option|choice)\s*(?:is)?\s*[:*)]?\s*([A-D])\b`),
	regexp.MustCompile(`\b([A-D])\)`),
	regexp.MustCompile(`\*\*([A-D])\*\*`),
	regexp.MustCompile(`(?m)^\s*([A-D])\s*$`),
}

// VerifyHumanEval extracts Python code from the response and runs it against
// the task's test assertions in a sandboxed python3 subprocess.
func (Verifier) VerifyHumanEval(responseText, testCode string) (bool, string) {
	var codeToTest string
	if m := codeBlockRe.FindStringSubmatch(responseText); m != nil {
		codeToTest = m[1]
	} else {
		codeToTest = responseText
	}
	fullScript := codeToTest + "\n\n" + testCode + "\n"

	tmpFile, err := os.CreateTemp("", "judge_humaneval_*.py")
	if err != nil {
		return false, "Execution error: " + err.Error()
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)
	if _, err := tmpFile.WriteString(fullScript); err != nil {
		tmpFile.Close()
		return false, "Execution error: " + err.Error()
	}
	tmpFile.Close()

	ctx, cancel := timeoutContext(6 * timeSecondsConst())
	defer cancel()
	proc := exec.CommandContext(ctx, "python3", tmpPath)
	var stderr strings.Builder
	proc.Stderr = &stderr

	err = proc.Run()
	if ctx.Err() != nil {
		return false, "Execution timed out (possible infinite loop)"
	}
	if err == nil {
		return true, "Unit tests passed: All assertions verified."
	}
	msg := stderr.String()
	if len(msg) > 300 {
		msg = msg[:300]
	}
	return false, "Unit test failed: " + strings.TrimSpace(msg)
}

// VerifyGSM8K extracts and normalizes the final numeric answer.
func (Verifier) VerifyGSM8K(responseText string, expected float64) (bool, string) {
	if m := gsm8kHashRe.FindStringSubmatch(responseText); m != nil {
		raw := strings.NewReplacer("$", "", ",", "").Replace(strings.TrimSpace(m[1]))
		if val, err := strconv.ParseFloat(raw, 64); err == nil {
			if abs(val-expected) < 0.05 {
				return true, fmt.Sprintf("Exact match: %v == %v", val, expected)
			}
			return false, fmt.Sprintf("Extracted final answer %v does not match expected %v", val, expected)
		}
	}

	nums := numberRe.FindAllString(responseText, -1)
	if len(nums) > 0 {
		last := strings.ReplaceAll(nums[len(nums)-1], ",", "")
		if val, err := strconv.ParseFloat(last, 64); err == nil {
			if abs(val-expected) < 0.05 {
				return true, fmt.Sprintf("Found matching numeric result: %v", val)
			}
			return false, fmt.Sprintf("Final number %v != expected %v", val, expected)
		}
	}
	return false, fmt.Sprintf("Could not extract numeric answer matching %v", expected)
}

// VerifyMMLU verifies the selected multiple-choice letter (A-D).
func (Verifier) VerifyMMLU(responseText, expectedLetter string) (bool, string) {
	clean := strings.TrimSpace(responseText)
	expected := strings.ToUpper(expectedLetter)

	for _, pat := range mmluPatterns {
		if m := pat.FindStringSubmatch(clean); m != nil {
			chosen := strings.ToUpper(m[1])
			if chosen == expected {
				return true, fmt.Sprintf("Correct choice selected: %s", chosen)
			}
			return false, fmt.Sprintf("Selected %s, expected %s", chosen, expected)
		}
	}
	if strings.HasPrefix(clean, expected) || strings.HasSuffix(clean, expected) {
		return true, fmt.Sprintf("Choice matched: %s", expected)
	}
	return false, fmt.Sprintf("Could not determine choice; expected %s", expected)
}

// VerifyIFEval verifies strict formatting, structural and negative constraints.
func (Verifier) VerifyIFEval(responseText string, rules map[string]interface{}) (bool, string) {
	text := strings.TrimSpace(responseText)

	if v, ok := rules["no_letter"]; ok {
		target := strings.ToLower(fmt.Sprintf("%v", v))
		if target != "" && strings.Contains(strings.ToLower(text), target) {
			count := strings.Count(strings.ToLower(text), target)
			return false, fmt.Sprintf("Constraint violated: Found forbidden letter '%s' %d time(s)", target, count)
		}
	}

	if raw, ok := rules["sentence_count"]; ok {
		expected := toInt(raw)
		sentences := splitSentences(text)
		if len(sentences) != expected {
			return false, fmt.Sprintf("Constraint violated: Expected %d sentence(s), got %d", expected, len(sentences))
		}
	}

	if prefix, ok := rules["line_prefix"]; ok {
		p := fmt.Sprintf("%v", prefix)
		for i, line := range nonEmptyLines(text) {
			if !strings.HasPrefix(line, p) {
				return false, fmt.Sprintf("Constraint violated on line %d: Missing prefix '%s'", i+1, p)
			}
		}
	}

	if raw, ok := rules["line_count"]; ok {
		expected := toInt(raw)
		lines := nonEmptyLines(text)
		if len(lines) != expected {
			return false, fmt.Sprintf("Constraint violated: Expected %d lines, got %d", expected, len(lines))
		}
	}

	if ch, ok := rules["forbidden_char"]; ok {
		c := fmt.Sprintf("%v", ch)
		if strings.Contains(text, c) {
			return false, fmt.Sprintf("Constraint violated: Contains forbidden character '%s'", c)
		}
	}

	if toBool(rules["raw_json"]) {
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(text), &parsed); err != nil {
			return false, fmt.Sprintf("Constraint violated: Output is not raw JSON (%v)", err)
		}
		if reqKeys, ok := rules["required_keys"].([]interface{}); ok {
			for _, k := range reqKeys {
				key := fmt.Sprintf("%v", k)
				if _, present := parsed[key]; !present {
					return false, fmt.Sprintf("JSON missing required key '%s'", key)
				}
			}
		}
	}

	words := wordRe.FindAllString(text, -1)
	if raw, ok := rules["word_count_min"]; ok {
		min := toInt(raw)
		if len(words) < min {
			return false, fmt.Sprintf("Word count %d is below minimum %d", len(words), min)
		}
	}
	if raw, ok := rules["word_count_max"]; ok {
		max := toInt(raw)
		if len(words) > max {
			return false, fmt.Sprintf("Word count %d exceeds maximum %d", len(words), max)
		}
	}

	if toBool(rules["no_digits"]) && digitRe.MatchString(text) {
		return false, "Constraint violated: Contains numbers/digits"
	}

	return true, "All instruction constraints strictly followed."
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}

func toBool(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func nonEmptyLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if s := strings.TrimSpace(l); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// splitSentences splits on ., ! and ? like the Python re.split(r"[.!?]+", ...).
func splitSentences(text string) []string {
	var out []string
	current := strings.Builder{}
	for _, r := range text {
		if r == '.' || r == '!' || r == '?' {
			if s := strings.TrimSpace(current.String()); s != "" {
				out = append(out, s)
			}
			current.Reset()
		} else {
			current.WriteRune(r)
		}
	}
	if s := strings.TrimSpace(current.String()); s != "" {
		out = append(out, s)
	}
	return out
}

func tempDir() string {
	d, _ := filepath.EvalSymlinks(os.TempDir())
	return d
}

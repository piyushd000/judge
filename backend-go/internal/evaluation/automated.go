package evaluation

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"time"
)

var anyCodeBlockRe = regexp.MustCompile("(?s)```(?:python|json)?\\s*(.*?)\\s*```")

// AutomatedEvaluator performs deterministic code and format validation on outputs.
type AutomatedEvaluator struct{}

// ValidatePythonCode syntax-checks Python code blocks using the local
// python3 interpreter (AST parse), mirroring the Python backend behavior.
func (AutomatedEvaluator) ValidatePythonCode(text string) map[string]interface{} {
	blocks := anyCodeBlockRe.FindAllStringSubmatch(text, -1)
	if len(blocks) == 0 {
		return map[string]interface{}{"has_code": false, "valid": true, "details": "No Python code blocks detected"}
	}

	errors := []string{}
	for i, block := range blocks {
		if err := pythonSyntaxCheck(block[1]); err != nil {
			errors = append(errors, fmt.Sprintf("Block #%d syntax error: %v", i+1, err))
		}
	}
	return map[string]interface{}{
		"has_code":     true,
		"blocks_count": len(blocks),
		"valid":        len(errors) == 0,
		"errors":       errors,
	}
}

func pythonSyntaxCheck(code string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	proc := exec.CommandContext(ctx, "python3", "-c", "import ast,sys; ast.parse(sys.stdin.read())")
	proc.Stdin = bytes.NewReader([]byte(code))
	out, err := proc.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("syntax check timed out")
		}
		return fmt.Errorf("%s", string(out))
	}
	return nil
}

// ValidateJSONOutput checks whether output contains valid JSON structures.
func (AutomatedEvaluator) ValidateJSONOutput(text string) map[string]interface{} {
	trimmed := text
	if isValidJSON(trimmed) {
		return map[string]interface{}{"is_json": true, "valid": true}
	}

	blocks := anyCodeBlockRe.FindAllStringSubmatch(text, -1)
	if len(blocks) > 0 {
		block := blocks[0][1]
		if isValidJSON(block) {
			return map[string]interface{}{"is_json": true, "valid": true}
		}
		return map[string]interface{}{"is_json": true, "valid": false, "error": "invalid JSON in code block"}
	}
	return map[string]interface{}{"is_json": false, "valid": true}
}

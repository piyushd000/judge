package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"judge/internal/events"
	"judge/internal/providers"
)

var toolCallOpenTag = "<" + "tool" + "_call" + ">"
var toolCallCloseTag = "</" + "tool" + "_call" + ">"

// toolCallRe matches the model-emitted tool invocation block.
var toolCallRe = regexp.MustCompile(`(?s)` + toolCallOpenTag + `(.*?)` + toolCallCloseTag)

// AgentSpec describes an autonomous agent run.
type AgentSpec struct {
	SessionID      string
	ModelID        string
	ProviderID     string
	Prompt         string
	APIKey         string
	CustomEndpoint string
	MaxSteps       int
}

// EmitFn streams agent events to the orchestrator.
type EmitFn func(events.EventType, map[string]interface{})

// AgentRunner orchestrates an autonomous agent loop with planning, tool
// invocation, and sandbox confinement.
type AgentRunner struct {
	spec      AgentSpec
	sandbox   *Sandbox
	tools     *ToolRegistry
	emit      EmitFn
	workspace string
}

func NewAgentRunner(spec AgentSpec, emit EmitFn) *AgentRunner {
	if spec.MaxSteps == 0 {
		spec.MaxSteps = 5
	}
	sandbox := NewSandbox(spec.SessionID, spec.ModelID)
	return &AgentRunner{
		spec:      spec,
		sandbox:   sandbox,
		tools:     NewToolRegistry(sandbox),
		emit:      emit,
		workspace: sandbox.WorkspaceDir(),
	}
}

func (a *AgentRunner) WorkspacePath() string { return a.workspace }

// Run executes the multi-turn autonomous agent loop and returns the transcript.
func (a *AgentRunner) Run(ctx context.Context) (string, error) {
	adapter := providers.Get(a.spec.ProviderID)
	if adapter == nil {
		return "", fmt.Errorf("Provider %s not available", a.spec.ProviderID)
	}

	// Mock provider: simulate a realistic agent plan + file write + verification.
	if a.spec.ProviderID == "mock" {
		return a.runMockAgent(ctx), nil
	}

	systemPrompt := "You are an autonomous engineering agent operating inside an isolated workspace.\n" +
		a.tools.ToolDescriptions() +
		"Plan your solution, write code, run verification commands, and output your final result."

	messages := []providers.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: a.spec.Prompt},
	}

	accumulated := ""
	for step := 0; step < a.spec.MaxSteps; step++ {
		if ctx.Err() != nil {
			break
		}

		a.emit(events.TextStreamed, map[string]interface{}{"delta": fmt.Sprintf("\n\n**[Agent Step %d]**\n", step+1)})
		stepText := ""

		err := adapter.StreamChat(ctx, providers.ChatParams{
			ModelID:     a.spec.ModelID,
			Messages:    messages,
			APIKey:      a.spec.APIKey,
			BaseURL:     a.spec.CustomEndpoint,
			Temperature: 0.7,
		}, func(chunk providers.StreamChunk) error {
			if chunk.DeltaText != "" {
				stepText += chunk.DeltaText
				accumulated += chunk.DeltaText
				a.emit(events.TextStreamed, map[string]interface{}{"delta": chunk.DeltaText})
			}
			return nil
		})
		// A stream error must never be swallowed once partial text arrived:
		// report it and stop the run so a truncated answer is not persisted
		// as "completed".
		if err != nil && ctx.Err() == nil {
			a.emit(events.ErrorOccurred, map[string]interface{}{"error": err.Error()})
			return accumulated, err
		}

		match := toolCallRe.FindStringSubmatch(stepText)
		if match == nil {
			break // agent concluded
		}

		var toolData map[string]interface{}
		if err := json.Unmarshal([]byte(strings.TrimSpace(match[1])), &toolData); err != nil {
			a.emit(events.ErrorOccurred, map[string]interface{}{"error": fmt.Sprintf("Tool execution failed: %v", err)})
			break
		}
		tName, _ := toolData["name"].(string)
		tArgs, _ := toolData["arguments"].(map[string]interface{})

		a.emit(events.ToolStarted, map[string]interface{}{"tool": tName, "arguments": tArgs})
		toolRes, toolErr := a.tools.ExecuteTool(tName, tArgs)
		if toolErr != nil {
			a.emit(events.ErrorOccurred, map[string]interface{}{"error": fmt.Sprintf("Tool execution failed: %v", toolErr)})
			break
		}
		a.emit(events.ToolCompleted, map[string]interface{}{"tool": tName, "result": toolRes})

		switch tName {
		case "write_file":
			a.emit(events.FileCreated, map[string]interface{}{"file": argStr(tArgs, "path")})
		case "edit_file":
			a.emit(events.FileUpdated, map[string]interface{}{"file": argStr(tArgs, "path")})
		}

		obsStr := "\n<" + "tool_observation" + ">\n" + JSONString(toolRes) + "\n</" + "tool_observation" + ">\n"
		messages = append(messages,
			providers.Message{Role: "assistant", Content: stepText},
			providers.Message{Role: "user", Content: obsStr},
		)
	}

	return accumulated, nil
}

func (a *AgentRunner) runMockAgent(ctx context.Context) string {
	emitWords := func(text string) {
		for _, word := range strings.Split(text, " ") {
			select {
			case <-ctx.Done():
				return
			default:
			}
			time.Sleep(20 * time.Millisecond)
			a.emit(events.TextStreamed, map[string]interface{}{"delta": word + " "})
		}
	}

	plan := fmt.Sprintf("**[Autonomous Agent Workflow (%s)]**\n\n", a.spec.ModelID) +
		"1. **Planning Phase**: Analyzed task specification.\n" +
		"2. **Tool Invocation**: Creating solution script in workspace...\n"
	emitWords(plan)

	// Tool 1: write_file
	a.emit(events.ToolStarted, map[string]interface{}{"tool": "write_file", "arguments": map[string]interface{}{"path": "main.py"}})
	codeContent := "# Agent generated solution\nprint('Verification passed')\n"
	if _, err := a.sandbox.WriteFile("main.py", codeContent); err != nil {
		a.emit(events.ErrorOccurred, map[string]interface{}{"error": err.Error()})
	}
	a.emit(events.ToolCompleted, map[string]interface{}{"tool": "write_file", "result": map[string]interface{}{"status": "success", "file": "main.py"}})
	a.emit(events.FileCreated, map[string]interface{}{"file": "main.py"})

	// Tool 2: execute_command (python3 main.py)
	a.emit(events.ToolStarted, map[string]interface{}{"tool": "execute_command", "arguments": map[string]interface{}{"command": "python3 main.py"}})
	cmdRes, _ := a.sandbox.ExecuteCommand("python3 main.py", 30*time.Second)
	a.emit(events.ToolCompleted, map[string]interface{}{"tool": "execute_command", "result": cmdRes})

	stdout := ""
	if cmdRes != nil {
		if s, ok := cmdRes["stdout"].(string); ok {
			stdout = strings.TrimSpace(s)
		}
	}

	finalVerdict := fmt.Sprintf("\n\n```python\n%s```\n\n**Execution Output:** `%s`\n\nTask completed successfully within isolated sandbox workspace.", codeContent, stdout)
	emitWords(finalVerdict)

	return plan + finalVerdict
}

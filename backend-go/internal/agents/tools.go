package agents

import (
	"encoding/json"
	"fmt"
	"time"
)

// ToolRegistry dispatches tool calls to the agent's isolated sandbox.
type ToolRegistry struct {
	sandbox *Sandbox
}

func NewToolRegistry(s *Sandbox) *ToolRegistry {
	return &ToolRegistry{sandbox: s}
}

func (t *ToolRegistry) ExecuteTool(toolName string, args map[string]interface{}) (map[string]interface{}, error) {
	switch toolName {
	case "write_file":
		return t.sandbox.WriteFile(argStr(args, "path"), argStr(args, "content"))
	case "read_file":
		return t.sandbox.ReadFile(argStr(args, "path"))
	case "edit_file":
		return t.sandbox.EditFile(argStr(args, "path"), argStr(args, "target"), argStr(args, "replacement"))
	case "list_dir":
		return map[string]interface{}{"files": t.sandbox.ListDir(argStr(args, "path"))}, nil
	case "execute_command":
		return t.sandbox.ExecuteCommand(argStr(args, "command"), argDuration(args, "timeout", 30))
	default:
		return nil, fmt.Errorf("Unknown tool: %s", toolName)
	}
}

func argStr(args map[string]interface{}, key string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func argDuration(args map[string]interface{}, key string, def float64) time.Duration {
	seconds := def
	if v, ok := args[key]; ok {
		if n, ok := v.(float64); ok {
			seconds = n
		}
	}
	return time.Duration(seconds * float64(time.Second))
}

// ToolCallTag builds the model-facing tool-call pseudo-tag via concatenation.
func ToolCallTag(open bool) string {
	name := "tool" + "_call"
	if open {
		return "<" + name + ">"
	}
	return "</" + name + ">"
}

// JSONString serializes a tool result map (mirrors Python json.dumps).
func JSONString(v map[string]interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func (t *ToolRegistry) ToolDescriptions() string {
	block := ToolCallTag(true) + `{"name": "tool_name", "arguments": {"arg": "val"}}` + ToolCallTag(false)
	return "Available Tools:\n" +
		"1. write_file(path: str, content: str): Create or overwrite a file in workspace.\n" +
		"2. read_file(path: str): Read contents of a workspace file.\n" +
		"3. edit_file(path: str, target: str, replacement: str): Replace text in a workspace file.\n" +
		"4. list_dir(path: str): List files in workspace.\n" +
		"5. execute_command(command: str): Run a bash command in workspace directory.\n\n" +
		"To call a tool, format as:\n" + block + "\n"
}

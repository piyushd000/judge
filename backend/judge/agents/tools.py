from typing import Dict, Any, Callable
from judge.agents.sandbox import AgentSandbox

class AgentToolRegistry:
    """Dispatches tool calls to the agent's isolated sandbox."""

    def __init__(self, sandbox: AgentSandbox):
        self.sandbox = sandbox

    async def execute_tool(self, tool_name: str, args: Dict[str, Any]) -> Dict[str, Any]:
        if tool_name == "write_file":
            return self.sandbox.write_file(args.get("path", ""), args.get("content", ""))
        elif tool_name == "read_file":
            return self.sandbox.read_file(args.get("path", ""))
        elif tool_name == "edit_file":
            return self.sandbox.edit_file(
                args.get("path", ""),
                args.get("target", ""),
                args.get("replacement", "")
            )
        elif tool_name == "list_dir":
            return {"files": self.sandbox.list_dir(args.get("path", "."))}
        elif tool_name == "execute_command":
            return await self.sandbox.execute_command(
                args.get("command", ""),
                args.get("timeout", 30.0)
            )
        else:
            raise ValueError(f"Unknown tool: {tool_name}")

    def get_tool_descriptions(self) -> str:
        return (
            "Available Tools:\n"
            "1. write_file(path: str, content: str): Create or overwrite a file in workspace.\n"
            "2. read_file(path: str): Read contents of a workspace file.\n"
            "3. edit_file(path: str, target: str, replacement: str): Replace text in a workspace file.\n"
            "4. list_dir(path: str): List files in workspace.\n"
            "5. execute_command(command: str): Run a bash command in workspace directory.\n\n"
            "To call a tool, format as:\n"
            "<tool_call>{\"name\": \"tool_name\", \"arguments\": {\"arg\": \"val\"}}</tool_call>\n"
        )

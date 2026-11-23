import json
import re
import asyncio
from typing import Callable, Awaitable, Dict, Any, List, Optional
from judge.models.events import EventType
from judge.agents.sandbox import AgentSandbox
from judge.agents.tools import AgentToolRegistry
from judge.providers.registry import registry

class AutonomousAgentRunner:
    """Orchestrates an autonomous agent loop with planning, tool invocation, and sandbox confinement."""

    def __init__(
        self,
        session_id: str,
        model_id: str,
        provider_id: str,
        prompt: str,
        api_key: str,
        custom_endpoint: Optional[str] = None,
        emit_fn: Optional[Callable[[EventType, Dict[str, Any]], Awaitable[None]]] = None,
        max_steps: int = 5
    ):
        self.session_id = session_id
        self.model_id = model_id
        self.provider_id = provider_id
        self.prompt = prompt
        self.api_key = api_key
        self.custom_endpoint = custom_endpoint
        self.emit_fn = emit_fn
        self.max_steps = max_steps

        self.sandbox = AgentSandbox(session_id, model_id)
        self.tools = AgentToolRegistry(self.sandbox)
        self.workspace_path = str(self.sandbox.workspace_dir)

    async def emit(self, event_type: EventType, payload: Dict[str, Any]):
        if self.emit_fn:
            await self.emit_fn(event_type, payload)

    async def run(self, stop_event: Optional[asyncio.Event] = None) -> str:
        """Run the multi-turn autonomous agent loop."""
        adapter = registry.get(self.provider_id)
        if not adapter:
            raise ValueError(f"Provider {self.provider_id} not available")

        # If running mock provider, simulate a realistic agent plan + file write + verification
        if self.provider_id == "mock":
            return await self._run_mock_agent(stop_event)

        # Standard agent loop for live LLMs
        system_prompt = (
            "You are an autonomous engineering agent operating inside an isolated workspace.\n"
            f"{self.tools.get_tool_descriptions()}\n"
            "Plan your solution, write code, run verification commands, and output your final result."
        )

        messages = [
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": self.prompt}
        ]

        accumulated_output = ""

        for step in range(self.max_steps):
            if stop_event and stop_event.is_set():
                break

            await self.emit(EventType.TEXT_STREAMED, {"delta": f"\n\n**[Agent Step {step+1}]**\n"})
            step_text = ""

            async for chunk in adapter.stream_chat(
                model_id=self.model_id,
                messages=messages,
                api_key=self.api_key,
                base_url=self.custom_endpoint,
                stop_event=stop_event
            ):
                if chunk.delta_text:
                    step_text += chunk.delta_text
                    accumulated_output += chunk.delta_text
                    await self.emit(EventType.TEXT_STREAMED, {"delta": chunk.delta_text})

            # Check for tool call
            match = re.search(r"<tool_call>(.*?)</tool_call>", step_text, re.DOTALL)
            if not match:
                # No more tools called, agent has concluded
                break

            try:
                tool_data = json.loads(match.group(1).strip())
                t_name = tool_data.get("name")
                t_args = tool_data.get("arguments", {})

                await self.emit(EventType.TOOL_STARTED, {"tool": t_name, "arguments": t_args})
                tool_res = await self.tools.execute_tool(t_name, t_args)
                await self.emit(EventType.TOOL_COMPLETED, {"tool": t_name, "result": tool_res})

                if t_name == "write_file":
                    await self.emit(EventType.FILE_CREATED, {"file": t_args.get("path")})
                elif t_name == "edit_file":
                    await self.emit(EventType.FILE_UPDATED, {"file": t_args.get("path")})

                # Append tool observation
                obs_str = f"\n<tool_observation>\n{json.dumps(tool_res)}\n</tool_observation>\n"
                messages.append({"role": "assistant", "content": step_text})
                messages.append({"role": "user", "content": obs_str})

            except Exception as e:
                await self.emit(EventType.ERROR_OCCURRED, {"error": f"Tool execution failed: {str(e)}"})
                break

        return accumulated_output

    async def _run_mock_agent(self, stop_event: Optional[asyncio.Event] = None) -> str:
        """Simulate autonomous agent workflow for mock/offline testing."""
        plan = f"**[Autonomous Agent Workflow ({self.model_id})]**\n\n"
        plan += "1. **Planning Phase**: Analyzed task specification.\n"
        plan += "2. **Tool Invocation**: Creating solution script in workspace...\n"

        for word in plan.split(" "):
            if stop_event and stop_event.is_set():
                return ""
            await asyncio.sleep(0.02)
            await self.emit(EventType.TEXT_STREAMED, {"delta": word + " "})

        # Tool 1: write_file
        await self.emit(EventType.TOOL_STARTED, {"tool": "write_file", "arguments": {"path": "main.py"}})
        code_content = "# Agent generated solution\nprint('Verification passed')\n"
        self.sandbox.write_file("main.py", code_content)
        await self.emit(EventType.TOOL_COMPLETED, {"tool": "write_file", "result": {"status": "success", "file": "main.py"}})
        await self.emit(EventType.FILE_CREATED, {"file": "main.py"})

        # Tool 2: execute_command (python main.py)
        await self.emit(EventType.TOOL_STARTED, {"tool": "execute_command", "arguments": {"command": "python3 main.py"}})
        cmd_res = await self.sandbox.execute_command("python3 main.py")
        await self.emit(EventType.TOOL_COMPLETED, {"tool": "execute_command", "result": cmd_res})

        final_verdict = (
            f"\n\n```python\n{code_content}```\n\n"
            f"**Execution Output:** `{cmd_res.get('stdout', '').strip()}`\n\n"
            "Task completed successfully within isolated sandbox workspace."
        )

        for word in final_verdict.split(" "):
            if stop_event and stop_event.is_set():
                return ""
            await asyncio.sleep(0.02)
            await self.emit(EventType.TEXT_STREAMED, {"delta": word + " "})

        return plan + final_verdict

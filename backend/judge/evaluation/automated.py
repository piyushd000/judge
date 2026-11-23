import ast
import json
import re
from typing import Dict, Any, List

class AutomatedEvaluator:
    """Performs deterministic code and format validation on outputs."""

    @staticmethod
    def validate_python_code(text: str) -> Dict[str, Any]:
        """Extract and syntax-check Python code blocks."""
        code_blocks = re.findall(r"```(?:python)?\s*(.*?)\s*```", text, re.DOTALL)
        if not code_blocks:
            return {"has_code": False, "valid": True, "details": "No Python code blocks detected"}

        errors = []
        for i, block in enumerate(code_blocks):
            try:
                ast.parse(block)
            except SyntaxError as e:
                errors.append(f"Block #{i+1} syntax error: {str(e)}")

        return {
            "has_code": True,
            "blocks_count": len(code_blocks),
            "valid": len(errors) == 0,
            "errors": errors
        }

    @staticmethod
    def validate_json_output(text: str) -> Dict[str, Any]:
        """Check if output contains valid JSON structures."""
        # Try direct parse
        try:
            json.loads(text.strip())
            return {"is_json": True, "valid": True}
        except Exception:
            pass

        # Try extracting ```json block
        blocks = re.findall(r"```(?:json)?\s*(.*?)\s*```", text, re.DOTALL)
        if blocks:
            try:
                json.loads(blocks[0].strip())
                return {"is_json": True, "valid": True}
            except Exception as e:
                return {"is_json": True, "valid": False, "error": str(e)}

        return {"is_json": False, "valid": True}

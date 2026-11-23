import re
import json
import asyncio
import tempfile
import sys
from pathlib import Path
from typing import Tuple, Dict, Any, Optional

class BenchmarkVerifier:
    """Deterministic, programmatic verifiers for LLM benchmark tasks."""

    @staticmethod
    async def verify_humaneval(response_text: str, test_code: str) -> Tuple[bool, str]:
        """Extract Python function from response and run against test assertions."""
        # Extract code from ```python ... ``` if present
        code_match = re.search(r"```(?:python)?\s*(.*?)\s*```", response_text, re.DOTALL)
        code_to_test = code_match.group(1) if code_match else response_text

        # Prepare temporary script
        full_script = f"{code_to_test}\n\n{test_code}\n"
        
        with tempfile.NamedTemporaryFile("w", suffix=".py", delete=False) as f:
            f.write(full_script)
            tmp_path = f.name

        try:
            proc = await asyncio.create_subprocess_exec(
                sys.executable, tmp_path,
                stdout=asyncio.subprocess.PIPE,
                stderr=asyncio.subprocess.PIPE
            )
            stdout, stderr = await asyncio.wait_for(proc.communicate(), timeout=6.0)
            exit_code = proc.returncode

            if exit_code == 0:
                return True, "Unit tests passed: All assertions verified."
            else:
                err_msg = stderr.decode("utf-8", errors="replace")[:300]
                return False, f"Unit test failed: {err_msg.strip()}"
        except asyncio.TimeoutError:
            try:
                proc.kill()
            except Exception:
                pass
            return False, "Execution timed out (possible infinite loop)"
        except Exception as e:
            return False, f"Execution error: {str(e)}"
        finally:
            try:
                Path(tmp_path).unlink(missing_ok=True)
            except Exception:
                pass

    @staticmethod
    def verify_gsm8k(response_text: str, expected_answer: float) -> Tuple[bool, str]:
        """Extract final numeric answer from chain-of-thought response."""
        # 1. Look for standard GSM8K format: #### <num>
        match = re.search(r"####\s*([$]?\s*[-+]?[0-9,]*\.?[0-9]+)", response_text)
        if match:
            raw_num = match.group(1).replace("$", "").replace(",", "").strip()
            try:
                val = float(raw_num)
                if abs(val - expected_answer) < 0.05:
                    return True, f"Exact match: {val} == {expected_answer}"
                return False, f"Extracted final answer {val} does not match expected {expected_answer}"
            except ValueError:
                pass

        # 2. Fallback: Search for numbers near the end of response
        nums = re.findall(r"[-+]?[0-9,]*\.?[0-9]+", response_text)
        if nums:
            try:
                last_num = float(nums[-1].replace(",", ""))
                if abs(last_num - expected_answer) < 0.05:
                    return True, f"Found matching numeric result: {last_num}"
                return False, f"Final number {last_num} != expected {expected_answer}"
            except ValueError:
                pass

        return False, f"Could not extract numeric answer matching {expected_answer}"

    @staticmethod
    def verify_mmlu(response_text: str, expected_letter: str) -> Tuple[bool, str]:
        """Verify multiple choice answer selection (A, B, C, D)."""
        clean = response_text.strip()
        expected = expected_letter.upper()

        # 1. Direct answer patterns like "Answer: B", "Option B", "**B**", "B)"
        patterns = [
            rf"(?:answer|option|choice)\s*(?:is)?\s*[:\*\)]?\s*([A-D])\b",
            rf"\b([A-D])\)",
            rf"\*\*([A-D])\*\*",
            rf"^\s*([A-D])\s*$"
        ]
        for pat in patterns:
            m = re.search(pat, clean, re.IGNORECASE)
            if m:
                chosen = m.group(1).upper()
                if chosen == expected:
                    return True, f"Correct choice selected: {chosen}"
                return False, f"Selected {chosen}, expected {expected}"

        # 2. Check if single letter appears prominently at start or end
        if clean.startswith(expected) or clean.endswith(expected):
            return True, f"Choice matched: {expected}"

        return False, f"Could not determine choice; expected {expected}"

    @staticmethod
    def verify_ifeval(response_text: str, rules: Dict[str, Any]) -> Tuple[bool, str]:
        """Verify strict formatting, structural, and negative constraints."""
        text = response_text.strip()

        # Rule: no_letter (e.g. no 'b')
        if "no_letter" in rules:
            target_char = rules["no_letter"].lower()
            if target_char in text.lower():
                count = text.lower().count(target_char)
                return False, f"Constraint violated: Found forbidden letter '{target_char}' {count} time(s)"

        # Rule: sentence_count
        if "sentence_count" in rules:
            expected_sentences = rules["sentence_count"]
            sentences = [s.strip() for s in re.split(r"[.!?]+", text) if s.strip()]
            if len(sentences) != expected_sentences:
                return False, f"Constraint violated: Expected {expected_sentences} sentence(s), got {len(sentences)}"

        # Rule: line_prefix
        if "line_prefix" in rules:
            prefix = rules["line_prefix"]
            lines = [l.strip() for l in text.split("\n") if l.strip()]
            for i, line in enumerate(lines):
                if not line.startswith(prefix):
                    return False, f"Constraint violated on line {i+1}: Missing prefix '{prefix}'"

        # Rule: line_count
        if "line_count" in rules:
            expected_lines = rules["line_count"]
            lines = [l.strip() for l in text.split("\n") if l.strip()]
            if len(lines) != expected_lines:
                return False, f"Constraint violated: Expected {expected_lines} lines, got {len(lines)}"

        # Rule: forbidden_char
        if "forbidden_char" in rules:
            char = rules["forbidden_char"]
            if char in text:
                return False, f"Constraint violated: Contains forbidden character '{char}'"

        # Rule: raw_json
        if rules.get("raw_json"):
            try:
                parsed = json.loads(text)
                for req_key in rules.get("required_keys", []):
                    if req_key not in parsed:
                        return False, f"JSON missing required key '{req_key}'"
            except Exception as e:
                return False, f"Constraint violated: Output is not raw JSON ({str(e)})"

        # Rule: word_count_min / max
        words = re.findall(r"\b\w+\b", text)
        if "word_count_min" in rules and len(words) < rules["word_count_min"]:
            return False, f"Word count {len(words)} is below minimum {rules['word_count_min']}"
        if "word_count_max" in rules and len(words) > rules["word_count_max"]:
            return False, f"Word count {len(words)} exceeds maximum {rules['word_count_max']}"

        # Rule: no_digits
        if rules.get("no_digits") and re.search(r"\d", text):
            return False, "Constraint violated: Contains numbers/digits"

        return True, "All instruction constraints strictly followed."

from typing import Dict, Any, List
from judge.providers.registry import registry
from judge.security.keystore import keystore

class AIEvaluator:
    """Invokes an independent evaluator model to score and review outputs against a rubric."""

    @staticmethod
    async def evaluate_outputs(
        prompt: str,
        outputs: List[Dict[str, str]], # [{"model_id": "...", "output": "..."}]
        evaluator_provider_id: str = "mock",
        evaluator_model_id: str = "judge-mock-reasoner"
    ) -> Dict[str, Any]:
        adapter = registry.get(evaluator_provider_id)
        if not adapter:
            return {"error": f"Evaluator provider {evaluator_provider_id} not found"}

        # Construct comparative evaluation prompt
        eval_instructions = (
            "You are an objective AI evaluation judge. Evaluate the following model responses to the user task.\n"
            "Score each model from 1.0 to 10.0 across:\n"
            "1. Instruction Adherence\n"
            "2. Accuracy & Completeness\n"
            "3. Code & Reasoning Quality\n"
            "4. Conciseness & Efficiency\n\n"
            f"User Prompt:\n{prompt}\n\n"
        )
        for i, item in enumerate(outputs):
            eval_instructions += f"--- Model {i+1} ({item['model_id']}) Output ---\n{item['output'][:1500]}\n\n"

        eval_instructions += "Provide your verdict with scores, pros/cons, and recommended winner."

        api_key = keystore.get_key(evaluator_provider_id) or ""
        base_url = keystore.get_base_url(evaluator_provider_id)

        critique = ""
        async for chunk in adapter.stream_chat(
            model_id=evaluator_model_id,
            messages=[{"role": "user", "content": eval_instructions}],
            api_key=api_key,
            base_url=base_url,
            temperature=0.2
        ):
            if chunk.delta_text:
                critique += chunk.delta_text
            if chunk.error:
                return {"error": chunk.error}

        return {
            "evaluator_model": evaluator_model_id,
            "verdict": critique
        }

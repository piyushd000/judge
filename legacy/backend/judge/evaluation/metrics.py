from typing import List, Dict, Any
from judge.models.schemas import ExecutionOut

class MetricsComparator:
    """Calculates objective comparison metrics across model executions."""

    @staticmethod
    def compare(executions: List[ExecutionOut]) -> Dict[str, Any]:
        if not executions:
            return {}

        valid = [e for e in executions if e.status.value == "completed"]
        if not valid:
            return {"summary": "No completed executions to compare"}

        fastest = min(valid, key=lambda e: e.duration_ms)
        most_economical = min(valid, key=lambda e: e.estimated_cost)
        highest_throughput = max(valid, key=lambda e: (e.output_tokens / (e.duration_ms / 1000.0)) if e.duration_ms > 0 else 0)

        rankings = []
        for e in valid:
            speed_tok_s = round(e.output_tokens / (e.duration_ms / 1000.0), 1) if e.duration_ms > 0 else 0.0
            rankings.append({
                "model_id": e.model_id,
                "provider_id": e.provider_id,
                "duration_ms": e.duration_ms,
                "input_tokens": e.input_tokens,
                "output_tokens": e.output_tokens,
                "estimated_cost": e.estimated_cost,
                "tokens_per_second": speed_tok_s,
                "is_fastest": e.id == fastest.id,
                "is_cheapest": e.id == most_economical.id,
            })

        return {
            "fastest_model": fastest.model_id,
            "cheapest_model": most_economical.model_id,
            "highest_throughput_model": highest_throughput.model_id,
            "rankings": rankings
        }

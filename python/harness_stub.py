"""
Minimal LangGraph-style supervisor stub.

This demonstrates the intended orchestration pattern without requiring
API keys or full LangGraph installation. When LangGraph is available,
replace the simple loop with a StateGraph + create_react_agent.

The stub:
1. Discovers the remote A2A agent (Go server)
2. Routes a user request to the appropriate skill
3. Collects the result and emits evidence
"""

import json
import os
from datetime import datetime, timezone
from pathlib import Path

import requests

BASE = os.getenv("A2A_BASE", "http://localhost:8080")
EVIDENCE_DIR = Path("evidence")
EVIDENCE_DIR.mkdir(exist_ok=True)

def call_a2a(message: str, skill: str = "") -> dict:
    payload = {
        "jsonrpc": "2.0",
        "method": "tasks/send",
        "params": {"message": message, "skill": skill},
        "id": int(datetime.now().timestamp()),
    }
    r = requests.post(f"{BASE}/a2a/v1", json=payload, timeout=30)
    r.raise_for_status()
    return r.json()

def supervisor(user_request: str) -> dict:
    """Simple rule-based supervisor (replace with LangGraph later)."""
    request_lower = user_request.lower()
    if any(k in request_lower for k in ["analyze", "codebase", "refactor", "review"]):
        skill = "analyze-codebase"
    else:
        skill = ""

    print(f"Supervisor routing to skill: {skill or 'default'}")
    result = call_a2a(user_request, skill=skill)

    evidence = {
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "request": user_request,
        "skill": skill,
        "a2a_response": result,
        "agent": "python-supervisor-stub",
    }
    path = EVIDENCE_DIR / f"supervisor-{datetime.now().strftime('%Y%m%d-%H%M%S')}.json"
    path.write_text(json.dumps(evidence, indent=2))
    print(f"Evidence: {path}")
    return evidence

if __name__ == "__main__":
    print("=== LangGraph-style Supervisor Stub ===")
    print("Make sure the Go A2A server is running on :8080\n")
    demo_request = "Analyze the current repository and suggest improvements for the hybrid architecture."
    supervisor(demo_request)

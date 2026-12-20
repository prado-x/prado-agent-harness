#!/usr/bin/env python3
"""
Prado Agent Harness — Python demo client
Discovers the Go A2A Agent Card and sends tasks via JSON-RPC.
Optionally runs a tiny LangGraph-style supervisor loop if langchain/langgraph are installed.
"""

import json
import os
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

import requests

BASE = os.getenv("A2A_BASE", "http://localhost:8080")
EVIDENCE_DIR = Path("evidence")
EVIDENCE_DIR.mkdir(exist_ok=True)

def discover_card():
    r = requests.get(f"{BASE}/.well-known/agent-card.json", timeout=10)
    r.raise_for_status()
    return r.json()

def send_task(message: str, skill: str = ""):
    payload = {
        "jsonrpc": "2.0",
        "method": "tasks/send",
        "params": {"message": message, "skill": skill},
        "id": 1,
    }
    r = requests.post(f"{BASE}/a2a/v1", json=payload, timeout=30)
    r.raise_for_status()
    return r.json()

def write_evidence(label: str, data: dict):
    ts = datetime.now(timezone.utc).strftime("%Y%m%d-%H%M%S")
    path = EVIDENCE_DIR / f"python-{ts}-{label}.json"
    path.write_text(json.dumps(data, indent=2))
    print(f"Evidence written: {path}")

def main():
    print("=== Prado Agent Harness — Python A2A Client ===\n")

    print("1. Discovering Agent Card...")
    card = discover_card()
    print(f"   Name: {card.get('name')}")
    print(f"   Skills: {[s.get('id') for s in card.get('skills', [])]}")
    write_evidence("agent-card", card)

    print("\n2. Sending analyze-codebase task...")
    resp = send_task(
        "Analyze the prado-agent-harness repository and suggest next improvements.",
        skill="analyze-codebase",
    )
    print(json.dumps(resp, indent=2))
    write_evidence("task-analyze", resp)

    print("\n3. Sending generic task...")
    resp2 = send_task("Hello from the Python client. Confirm the hybrid harness is alive.")
    print(json.dumps(resp2, indent=2))
    write_evidence("task-echo", resp2)

    print("\nDone. Evidence artifacts are in ./evidence/")
    print("Go server also writes its own evidence files.")

if __name__ == "__main__":
    try:
        main()
    except requests.exceptions.ConnectionError:
        print("Error: Could not connect to A2A server at", BASE)
        print("Start it first with: cd go && go run ./cmd/a2a-server")
        sys.exit(1)

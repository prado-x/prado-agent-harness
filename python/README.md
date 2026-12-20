# Python side (LangGraph)

This directory will contain the agent brains:

- `harness/` — package with supervisor, specialist agents, RAG tools, and evidence emission.
- `pyproject.toml` — managed with `uv`.
- Demo entry point that talks to the Go A2A server.

## Planned stack

- LangGraph + LangChain
- Corrective RAG (retriever + grader + rewriter)
- Optional skill proposal with human gate
- Evidence artifact emission after each mission

## Status

Skeleton only. Implementation starts in Phase 0.

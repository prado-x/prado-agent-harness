# Go side (A2A runtime)

This directory will contain the high-performance runtime:

- `cmd/a2a-server/` — A2A JSON-RPC server that serves the Agent Card and handles tasks.
- Tool gateway and evidence store.
- Task lifecycle management.

## Planned stack

- Standard library + chi or std HTTP
- JSON-RPC 2.0 for A2A
- Optional SQLite or file-based evidence store

## Status

Skeleton only. Implementation starts in Phase 0.

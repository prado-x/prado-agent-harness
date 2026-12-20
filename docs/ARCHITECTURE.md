# Architecture notes

## Design principles

1. **A2A is the interoperability boundary**  
   Agents (local or remote) communicate only via A2A. No shared memory or direct tool access across process boundaries.

2. **Python owns reasoning**  
   LangGraph supervisor decides routing. Specialist agents use tools and RAG. Skills live here.

3. **Go owns serving and evidence**  
   The A2A server, task state machine, and evidence collection are in Go for performance and operational simplicity.

4. **Evidence is mandatory**  
   Every completed task produces a structured artifact that can be reviewed by a human or another agent.

## Next concrete steps

1. Minimal A2A server in Go that serves the example Agent Card and echoes tasks.
2. LangGraph supervisor in Python that can call the Go server as an A2A agent.
3. One specialist agent with a simple tool.
4. Evidence artifact written to disk after each mission.

This keeps the surface small while demonstrating the hybrid signature.

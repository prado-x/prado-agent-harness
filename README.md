# prado-agent-harness

**Hybrid Python + Go agent harness with A2A as a first-class citizen.**

A model-agnostic multi-agent system designed for software engineering workflows and knowledge tasks. Orchestration lives in LangGraph (Python). High-performance runtime, A2A server, and tool gateway live in Go. Every mission produces reviewable evidence.

> Portfolio project by Vinicius Prado (Prado Engineering). Complements the private ASF (Agentic Software Factory) with a public, focused demonstration of modern agent architectures.

[Leia em português](#português)

## Why this project?

Most agent frameworks either:
- Hide the runtime and force you into one model, or
- Are pure Python with limited performance and weak interoperability.

This harness treats **A2A (Agent2Agent)** as a native protocol. Agents can discover each other via Agent Cards and delegate tasks without sharing memory or tools. The Python side (LangGraph + LangChain) handles reasoning, RAG, and skills. The Go side handles serving, concurrency, and evidence collection.

## Core ideas

- **A2A-native**: Agents publish Agent Cards (`/.well-known/agent-card.json`) and accept tasks over JSON-RPC / HTTP.
- **Hybrid runtime**: Python for agent brains (LangGraph supervisor + specialists). Go for the A2A server, tool gateway, and workers.
- **Evidence by default**: Every mission emits a structured evidence artifact (traces, tool calls, RAG citations, decisions).
- **Corrective RAG**: Retrieval with grading and query rewriting when results are weak.
- **Skills with optional human gate**: Agents can propose new skills; approval is configurable (not open by default).
- **Model-agnostic**: Works with OpenAI, Anthropic, local models, or any OpenAI-compatible endpoint.

## Architecture (high-level)

```
┌───────────────────────────────────────────┐
│              Python (LangGraph)                  │
│  Supervisor → Specialist Agents → Tools / RAG     │
│         ↓ (A2A client calls)                    │
├───────────────────────────────────────────┤
│                   Go Runtime                       │
│  A2A Server  ·  Tool Gateway  ·  Evidence Store    │
│  Agent Card discovery  ·  Task lifecycle           │
└───────────────────────────────────────────┘
```

## Project status

**Phase 0 — Foundation** (functional demo ready)

- [x] Repository and design intent
- [x] A2A Agent Card + basic JSON-RPC server (Go)
- [x] Python client that discovers the card and sends tasks
- [x] Minimal evidence artifact (written by both sides)
- [ ] Full LangGraph supervisor + specialist agents (next)
- [ ] Corrective RAG example over a sample codebase (next)
- [x] Demo mission (analyze-codebase skill + evidence)

## Quick start

```bash
# Clone
git clone https://github.com/prado-x/prado-agent-harness.git
cd prado-agent-harness

# Terminal 1 — Go A2A server
cd go
go run ./cmd/a2a-server
# Server listens on http://localhost:8080
# Agent Card: http://localhost:8080/.well-known/agent-card.json

# Terminal 2 — Python client
cd python
pip install -r requirements.txt
python demo.py
```

The Python demo:
1. Fetches the Agent Card
2. Sends an `analyze-codebase` task
3. Sends a generic task
4. Writes evidence JSON files to `./evidence/`

The Go server also writes its own evidence files.

## License

Apache-2.0. See [LICENSE](LICENSE).

---

## Português

**Harness de agentes híbrido Python + Go com A2A como cidadão de primeira classe.**

Sistema multi-agente model-agnostic pensado para fluxos de engenharia de software e tarefas de conhecimento. A orquestração fica no LangGraph (Python). O runtime de alta performance, servidor A2A e gateway de tools ficam em Go. Toda missão gera evidência revisável.

> Projeto de portfólio de Vinicius Prado (Prado Engineering). Complementa o ASF privado (Agentic Software Factory) com uma demonstração pública e focada de arquiteturas modernas de agentes.

### Status do projeto

**Fase 0 — Fundação** (demo funcional pronto)

- [x] Repositório e intenção de design
- [x] Agent Card A2A + servidor JSON-RPC básico (Go)
- [x] Cliente Python que descobre o card e envia tasks
- [x] Artefato de evidência mínimo (escrito pelos dois lados)
- [ ] Supervisor LangGraph completo + agentes especialistas (próximo)
- [ ] Exemplo de RAG corretivo (próximo)
- [x] Missão de demo (skill analyze-codebase + evidência)

### Quick start

```bash
git clone https://github.com/prado-x/prado-agent-harness.git
cd prado-agent-harness

# Terminal 1 — servidor Go
cd go && go run ./cmd/a2a-server

# Terminal 2 — cliente Python
cd python && pip install -r requirements.txt && python demo.py
```

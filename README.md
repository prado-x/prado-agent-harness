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

**Phase 0 — Foundation** (current)

- [x] Repository and design intent
- [ ] A2A Agent Card + basic JSON-RPC server (Go)
- [ ] LangGraph supervisor + one specialist agent (Python)
- [ ] Minimal evidence artifact
- [ ] Corrective RAG example over a sample codebase
- [ ] Demo mission (e.g. "analyze a repository and propose a refactoring plan")

## Quick start (planned)

```bash
# Clone
git clone https://github.com/prado-x/prado-agent-harness.git
cd prado-agent-harness

# Go A2A server (once implemented)
cd go && go run ./cmd/a2a-server

# Python agent (once implemented)
cd python && uv run python -m harness.demo
```

## License

Apache-2.0 (planned). See [LICENSE](LICENSE).

---

## Português

**Harness de agentes híbrido Python + Go com A2A como cidadão de primeira classe.**

Sistema multi-agente model-agnostic pensado para fluxos de engenharia de software e tarefas de conhecimento. A orquestração fica no LangGraph (Python). O runtime de alta performance, servidor A2A e gateway de tools ficam em Go. Toda missão gera evidência revisável.

> Projeto de portfólio de Vinicius Prado (Prado Engineering). Complementa o ASF privado (Agentic Software Factory) com uma demonstração pública e focada de arquiteturas modernas de agentes.

### Por que este projeto?

A maioria dos frameworks de agentes ou esconde o runtime e te força a um modelo, ou é puro Python com limitações de performance e interoperabilidade. Este harness trata o **A2A (Agent2Agent)** como protocolo nativo. Agentes se descobrem via Agent Cards e delegam tarefas sem compartilhar memória ou tools. O lado Python (LangGraph + LangChain) cuida do raciocínio, RAG e skills. O lado Go cuida de serving, concorrência e coleta de evidência.

### Ideias centrais

- **A2A nativo**: Agentes publicam Agent Cards e aceitam tasks via JSON-RPC/HTTP.
- **Runtime híbrido**: Python para os cérebros (supervisor LangGraph + especialistas). Go para servidor A2A, tool gateway e workers.
- **Evidência por padrão**: Toda missão emite um artefato estruturado (traces, tool calls, citações do RAG, decisões).
- **RAG corretivo**: Retrieval com grading e reescrita de query quando o resultado é fraco.
- **Skills com gate humano opcional**: Agentes podem propor skills; aprovação é configurável.
- **Model-agnostic**: Funciona com OpenAI, Anthropic, modelos locais ou qualquer endpoint OpenAI-compatible.

### Status do projeto

**Fase 0 — Fundação** (atual)

- [x] Repositório e intenção de design
- [ ] Agent Card A2A + servidor JSON-RPC básico (Go)
- [ ] Supervisor LangGraph + um agente especialista (Python)
- [ ] Artefato de evidência mínimo
- [ ] Exemplo de RAG corretivo sobre um codebase de amostra
- [ ] Missão de demo (ex.: analisar um repositório e propor um plano de refatoração)

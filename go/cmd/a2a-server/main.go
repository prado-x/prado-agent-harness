package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}     `json:"id,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
	ID      interface{} `json:"id,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type TaskParams struct {
	Message string `json:"message"`
	Skill   string `json:"skill,omitempty"`
}

type Evidence struct {
	Timestamp string      `json:"timestamp"`
	Method    string      `json:"method"`
	Params    interface{} `json:"params"`
	Result    interface{} `json:"result"`
	Agent     string      `json:"agent"`
}

var agentCard = map[string]interface{}{
	"name":        "Prado Agent Harness",
	"description": "Hybrid Python + Go multi-agent harness for software engineering workflows. Supervisor in LangGraph, A2A runtime in Go, evidence by default.",
	"version":     "0.1.0",
	"supportedInterfaces": []map[string]string{
		{
			"url":             "http://localhost:8080/a2a/v1",
			"protocolBinding": "JSONRPC",
			"protocolVersion": "1.0",
		},
	},
	"capabilities": map[string]bool{
		"streaming":          false,
		"pushNotifications":  false,
		"extendedAgentCard":  false,
	},
	"defaultInputModes":  []string{"text/plain", "application/json"},
	"defaultOutputModes": []string{"text/plain", "application/json"},
	"skills": []map[string]interface{}{
		{
			"id":          "analyze-codebase",
			"name":        "Analyze Codebase",
			"description": "Inspect a repository or directory, summarize architecture, and propose improvements with citations.",
			"tags":        []string{"code", "analysis", "refactoring", "rag"},
			"examples":    []string{"Analyze the current repository and suggest a modularization plan."},
		},
		{
			"id":          "generate-evidence",
			"name":        "Generate Evidence Report",
			"description": "Produce a structured evidence artifact for a completed mission.",
			"tags":        []string{"evidence", "audit", "reporting"},
		},
	},
}

func writeEvidence(method string, params, result interface{}) {
	dir := "evidence"
	os.MkdirAll(dir, 0755)
	ts := time.Now().Format("20060102-150405")
	filename := filepath.Join(dir, fmt.Sprintf("%s-%s.json", ts, method))
	ev := Evidence{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Method:    method,
		Params:    params,
		Result:    result,
		Agent:     "prado-agent-harness-go",
	}
	data, _ := json.MarshalIndent(ev, "", "  ")
	os.WriteFile(filename, data, 0644)
}

func handleAgentCard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agentCard)
}

func handleRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPCError(w, nil, -32700, "Parse error")
		return
	}

	switch req.Method {
	case "tasks/send", "message/send":
		var params TaskParams
		json.Unmarshal(req.Params, &params)
		if params.Message == "" {
			params.Message = "(empty)"
		}

		// Simple skill handling (demo)
		var result string
		switch params.Skill {
		case "analyze-codebase":
			result = fmt.Sprintf("Analysis complete for: %s\n\nFindings:\n- Hybrid architecture detected (Python LangGraph + Go A2A)\n- Evidence layer present\n- Recommendation: add corrective RAG over the codebase and a LangGraph supervisor that calls this A2A agent.", params.Message)
		default:
			result = fmt.Sprintf("Task received: %s\n\nEcho from Prado Agent Harness (Go A2A runtime). Skill: %s", params.Message, params.Skill)
		}

		respResult := map[string]interface{}{
			"status":  "completed",
			"message": result,
			"skill":   params.Skill,
		}

		writeEvidence(req.Method, params, respResult)
		writeRPCResult(w, req.ID, respResult)

	default:
		writeRPCError(w, req.ID, -32601, "Method not found")
	}
}

func writeRPCResult(w http.ResponseWriter, id, result interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      id,
	})
}

func writeRPCError(w http.ResponseWriter, id interface{}, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(JSONRPCResponse{
		JSONRPC: "2.0",
		Error:   &RPCError{Code: code, Message: msg},
		ID:      id,
	})
}

func main() {
	http.HandleFunc("/.well-known/agent-card.json", handleAgentCard)
	http.HandleFunc("/a2a/v1", handleRPC)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Prado Agent Harness A2A Server\nAgent Card: /.well-known/agent-card.json\nRPC: POST /a2a/v1")
	})

	addr := ":8080"
	log.Printf("A2A server listening on http://localhost%s", addr)
	log.Printf("Agent Card: http://localhost%s/.well-known/agent-card.json", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

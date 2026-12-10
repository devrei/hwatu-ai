// Package agents lets language models play as arena players.
package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Message is one chat turn.
type Message struct {
	Role      string     `json:"role"` // system, user, assistant or tool
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"` // functions the assistant asked to run
	ToolName  string     `json:"tool_name,omitempty"`  // on a tool message: which function answered
}

// Tool describes one function the model may call. Parameters is a JSON
// schema, the same shape OpenAI, Anthropic and Ollama all use.
type Tool struct {
	Type     string       `json:"type"` // always "function"
	Function ToolFunction `json:"function"`
}

// ToolFunction is a tool's name, what it does, and its arguments' schema.
type ToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolCall is the model asking for one function to be run.
type ToolCall struct {
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"` // a JSON object; RawMessage keeps it unparsed
	} `json:"function"`
}

// Ollama talks to a local Ollama server's chat API.
type Ollama struct {
	BaseURL string // e.g. http://localhost:11434
	HTTP    *http.Client
}

// NewOllama returns a client for the default local server.
func NewOllama() *Ollama {
	return &Ollama{BaseURL: "http://localhost:11434", HTTP: &http.Client{Timeout: 5 * time.Minute}}
}

type chatRequest struct {
	Model    string         `json:"model"`
	Messages []Message      `json:"messages"`
	Stream   bool           `json:"stream"`
	Tools    []Tool         `json:"tools,omitempty"`
	Format   any            `json:"format,omitempty"` // "json" or a JSON schema
	Think    any            `json:"think,omitempty"`  // reasoning effort for models that support it
	Options  map[string]any `json:"options,omitempty"`
}

type chatResponse struct {
	Message Message `json:"message"`
	Error   string  `json:"error"`
}

// Chat sends the conversation and returns the model's reply text.
// It is a plain HTTP POST of JSON, like fetch() with a JSON body in TypeScript.
// ctx lets the caller set a deadline or cancel the request.
func (o *Ollama) Chat(ctx context.Context, model string, msgs []Message, format, think any) (string, error) {
	m, err := o.send(ctx, chatRequest{Model: model, Messages: msgs, Format: format, Think: think})
	return m.Content, err
}

// ChatTools offers the model some tools and returns its whole reply: either
// text, or ToolCalls naming functions for the caller to run. The caller runs
// them, appends the results as "tool" messages and calls again: the model
// never runs code itself.
func (o *Ollama) ChatTools(ctx context.Context, model string, msgs []Message, tools []Tool, think any) (Message, error) {
	return o.send(ctx, chatRequest{Model: model, Messages: msgs, Tools: tools, Think: think})
}

func (o *Ollama) send(ctx context.Context, r chatRequest) (Message, error) {
	r.Options = map[string]any{"temperature": 0.7}
	body, err := json.Marshal(r)
	if err != nil {
		return Message{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return Message{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.HTTP.Do(req)
	if err != nil {
		return Message{}, err
	}
	defer resp.Body.Close() // defer: run this when send returns, whatever happens
	var out chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return Message{}, fmt.Errorf("ollama: unreadable response (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Error != "" {
		return Message{}, fmt.Errorf("ollama: status %d: %s", resp.StatusCode, out.Error)
	}
	return out.Message, nil
}

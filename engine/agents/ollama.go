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
	Role    string `json:"role"` // system, user or assistant
	Content string `json:"content"`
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
	body, err := json.Marshal(chatRequest{Model: model, Messages: msgs, Format: format, Think: think,
		Options: map[string]any{"temperature": 0.7}})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close() // defer: run this when Chat returns, whatever happens
	var out chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("ollama: unreadable response (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Error != "" {
		return "", fmt.Errorf("ollama: status %d: %s", resp.StatusCode, out.Error)
	}
	return out.Message.Content, nil
}

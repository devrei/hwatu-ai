package agents

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devrei/hwatu-ai/engine/view"
)

func TestChatToolsSendsToolsAndReturnsCalls(t *testing.T) {
	var got chatRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("bad request: %v", err)
		}
		// The shape Ollama sends back when the model wants a function run.
		w.Write([]byte(`{"message":{"role":"assistant","content":"",
			"tool_calls":[{"function":{"name":"unseen_cards","arguments":{"month":3}}}]}}`))
	}))
	defer srv.Close()
	o := &Ollama{BaseURL: srv.URL, HTTP: srv.Client()}

	tools := []view.Tool{{Type: "function", Function: view.ToolFunction{Name: "unseen_cards", Description: "d",
		Parameters: map[string]any{"type": "object"}}}}
	reply, err := o.ChatTools(context.Background(), "m", []Message{{Role: "user", Content: "hi"}}, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tools) != 1 || got.Tools[0].Function.Name != "unseen_cards" || got.Format != nil {
		t.Errorf("request tools %+v format %v", got.Tools, got.Format)
	}
	if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].Function.Name != "unseen_cards" ||
		string(reply.ToolCalls[0].Function.Arguments) != `{"month":3}` {
		t.Errorf("reply %+v", reply)
	}
}

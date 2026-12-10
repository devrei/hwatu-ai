package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"hwatu-ai/arena"
)

// connect starts the server and a client joined by an in-memory pipe: the
// same messages an MCP client would send over stdio, without a process.
func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := New(arena.Greedy{}).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		b.WriteString(c.(*mcp.TextContent).Text)
	}
	return b.String(), res.IsError
}

func TestToolsAreListed(t *testing.T) {
	cs := connect(t)
	var names []string
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	want := "my_turn new_game pile_breakdown play_move score_if unseen_cards"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("tools %q, want %q", got, want)
	}
}

// TestPlayAWholeGame plays seed 5 by always choosing the first move.
func TestPlayAWholeGame(t *testing.T) {
	cs := connect(t)
	if out, isErr := call(t, cs, "my_turn", nil); !isErr || !strings.Contains(out, "new_game first") {
		t.Errorf("my_turn before a game: %q", out)
	}
	out, _ := call(t, cs, "new_game", map[string]any{"seed": 5})
	if !strings.Contains(out, "seed 5") || !strings.Contains(out, "m1:") {
		t.Fatalf("new_game: %s", out)
	}
	if out, isErr := call(t, cs, "unseen_cards", map[string]any{"month": 3}); isErr || !strings.Contains(out, "cherry") {
		t.Errorf("unseen_cards: %s", out)
	}
	if out, isErr := call(t, cs, "play_move", map[string]any{"move": "m99", "reason": "x"}); !isErr || !strings.Contains(out, "not one of the offered") {
		t.Errorf("bad move: %s", out)
	}
	for moves := 0; !strings.Contains(out, "Game over"); moves++ {
		if moves > 100 {
			t.Fatal("game never ended")
		}
		var isErr bool
		out, isErr = call(t, cs, "play_move", map[string]any{"move": "m1", "reason": "first"})
		if isErr || !strings.Contains(out, "you: ") {
			t.Fatalf("play_move: %s", out)
		}
	}
	if out, isErr := call(t, cs, "play_move", map[string]any{"move": "m1", "reason": "again"}); !isErr {
		t.Errorf("move after the end accepted: %s", out)
	}
}

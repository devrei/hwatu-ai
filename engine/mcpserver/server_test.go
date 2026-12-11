package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
)

// connect starts the server and a client joined by an in-memory pipe: the
// same messages an MCP client would send over stdio, without a process.
// Saved games are appended to saved.
func connect(t *testing.T, saved *[]arena.Record) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	save := func(_ context.Context, _ game.Rules, rec arena.Record) (int64, error) {
		*saved = append(*saved, rec)
		return int64(len(*saved)), nil
	}
	if _, err := New(arena.Greedy{}, save).Connect(ctx, st, nil); err != nil {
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
	cs := connect(t, &[]arena.Record{})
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
	var saved []arena.Record
	cs := connect(t, &saved)
	if out, isErr := call(t, cs, "my_turn", nil); !isErr || !strings.Contains(out, "new_game first") {
		t.Errorf("my_turn before a game: %q", out)
	}
	out, _ := call(t, cs, "new_game", map[string]any{"seed": 5, "player": "Test Model 1"})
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
	if !strings.Contains(out, "Saved as game 1.") {
		t.Errorf("last reply does not say it was saved: %s", out)
	}
	if out, isErr := call(t, cs, "play_move", map[string]any{"move": "m1", "reason": "again"}); !isErr {
		t.Errorf("move after the end accepted: %s", out)
	}

	if len(saved) != 1 {
		t.Fatalf("%d games saved", len(saved))
	}
	rec := saved[0]
	if err := arena.Verify(game.DefaultRules(), rec); err != nil {
		t.Fatal(err)
	}
	const name = "Test Model 1 (self-reported, via MCP from test)"
	if rec.Seats[0] != name || rec.Seats[1] != "greedy" {
		t.Errorf("seats %q", rec.Seats)
	}
	// The first move carries everything said before it: the lookup, the
	// refused move and the play itself, in order, with the reason.
	first := rec.Decisions[0].Why
	if first == nil || first.Reason != "first" || first.Model != name || len(first.Attempts) != 3 {
		t.Fatalf("first explanation %+v", first)
	}
	steps := []string{"unseen_cards", "play_move", "play_move"}
	for i, a := range first.Attempts {
		if a.Tools[0].Name != steps[i] {
			t.Errorf("step %d is %s, want %s", i, a.Tools[0].Name, steps[i])
		}
	}
	if first.Attempts[1].Problem == "" || first.Attempts[2].Problem != "" {
		t.Errorf("problems %q / %q", first.Attempts[1].Problem, first.Attempts[2].Problem)
	}
	if second := rec.Decisions[1]; second.Seat == 0 && len(second.Why.Attempts) != 1 {
		t.Errorf("second move kept earlier steps: %+v", second.Why)
	}
}

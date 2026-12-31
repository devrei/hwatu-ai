package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/devrei/hwatu-ai/engine/store"
)

// TestOverStdio builds the command and talks to it the way Claude Code
// does: a separate process, JSON-RPC messages over its stdin and stdout.
func TestOverStdio(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a binary")
	}
	dir := t.TempDir()
	bin, dbPath := filepath.Join(dir, "hwatu-mcp"), filepath.Join(dir, "arena.db")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	ctx := context.Background()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).
		Connect(ctx, &mcp.CommandTransport{Command: exec.Command(bin, "-bot", "random", "-db", dbPath)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	if !strings.Contains(cs.InitializeResult().Instructions, "new_game") {
		t.Error("no instructions sent on connect")
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "new_game", Arguments: map[string]any{"seed": 7}})
	if err != nil || res.IsError {
		t.Fatalf("new_game: %v %+v", err, res)
	}
	got := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(got, "against random") {
		t.Errorf("new_game said %q", got)
	}
	for moves := 0; !strings.Contains(got, "Game over"); moves++ {
		if moves > 100 {
			t.Fatal("game never ended")
		}
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "play_move", Arguments: map[string]any{"move": "m1", "reason": "first"}})
		if err != nil || res.IsError {
			t.Fatalf("play_move: %v %+v", err, res)
		}
		got = res.Content[0].(*mcp.TextContent).Text
	}
	if !strings.Contains(got, "Saved as game") {
		t.Fatalf("not saved: %s", got)
	}

	// The game is in the database, verified, with the player's reasons.
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ds, err := db.Decisions(ctx, 1)
	if err != nil || len(ds) == 0 {
		t.Fatalf("decisions %v %v", ds, err)
	}
	var reasons int
	for _, d := range ds {
		if d.Why != nil && d.Why.Reason == "first" {
			reasons++
		}
	}
	if reasons == 0 {
		t.Error("no reasons saved")
	}
}

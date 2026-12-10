package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestOverStdio builds the command and talks to it the way Claude Code
// does: a separate process, JSON-RPC messages over its stdin and stdout.
func TestOverStdio(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a binary")
	}
	bin := filepath.Join(t.TempDir(), "hwatu-mcp")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	ctx := context.Background()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).
		Connect(ctx, &mcp.CommandTransport{Command: exec.Command(bin, "-bot", "random")}, nil)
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
	if got := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(got, "against random") {
		t.Errorf("new_game said %q", got)
	}
}

// Command mcp serves Hwatu over MCP on stdin and stdout, so an MCP client
// such as Claude Code can play a game against a bot. Add it to Claude Code
// from the engine/ folder with:
//
//	go build -o bin/hwatu-mcp ./cmd/mcp
//	claude mcp add hwatu -- "$PWD/bin/hwatu-mcp"
//
// then ask Claude to play a game of Hwatu.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"hwatu-ai/arena"
	"hwatu-ai/mcpserver"
)

func main() {
	botName := flag.String("bot", "greedy", "opponent: greedy or random")
	flag.Parse()
	// stdout carries the protocol, so anything for people goes to stderr.
	log.SetOutput(os.Stderr)

	var bot arena.Player
	switch *botName {
	case "greedy":
		bot = arena.Greedy{}
	case "random":
		bot = arena.NewRandom(1)
	default:
		fmt.Fprintf(os.Stderr, "mcp: unknown bot %q (greedy or random)\n", *botName)
		os.Exit(2)
	}
	if err := mcpserver.New(bot, nil).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

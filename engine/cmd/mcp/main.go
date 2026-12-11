// Command mcp serves Hwatu over MCP on stdin and stdout, so an MCP client
// such as Claude Code can play a game against a bot. Add it to Claude Code
// from the engine/ folder with:
//
//	go build -o bin/hwatu-mcp ./cmd/mcp
//	claude mcp add hwatu -- "$PWD/bin/hwatu-mcp"
//
// then ask Claude to play a game of Hwatu. Finished games are verified and
// saved to engine/data/arena.db (found from the binary's own location, since
// the client may start it from any folder), like every arena game.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/mcpserver"
	"github.com/devrei/hwatu-ai/engine/store"
)

func main() {
	botName := flag.String("bot", "greedy", "opponent: greedy or random")
	dbPath := flag.String("db", defaultDB(), `SQLite database for finished games; "" keeps none`)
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
	var save mcpserver.Saver
	if *dbPath != "" {
		if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
			log.Fatal(err)
		}
		db, err := store.Open(*dbPath)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		save = saver(db, bot.Name())
	}
	if err := mcpserver.New(bot, save).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

// defaultDB is data/arena.db beside the bin/ folder holding this program.
// Under go run the program lives in a temporary folder, so pass -db there.
func defaultDB() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "..", "data", "arena.db")
}

// saver keeps each game as a one-game tournament, so it shows up in the
// standings and can be exported with cmd/replay like any other.
func saver(db *store.Store, botName string) mcpserver.Saver {
	return func(ctx context.Context, rules game.Rules, rec arena.Record) (int64, error) {
		var ids [2]int64
		for i, name := range rec.Seats {
			kind := "agent"
			if name == botName {
				kind = "bot"
			}
			id, err := db.Player(ctx, name, kind)
			if err != nil {
				return 0, err
			}
			ids[i] = id
		}
		tid, err := db.StartTournament(ctx, rules, fmt.Sprintf("mcp: %s vs %s, seed %d", rec.Seats[0], rec.Seats[1], rec.Seed))
		if err != nil {
			return 0, err
		}
		id, err := db.SaveGame(ctx, tid, ids, rec)
		if err != nil {
			return 0, err
		}
		return id, db.FinishTournament(ctx, tid)
	}
}

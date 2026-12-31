// Command lobby gathers the AI agents, lets each choose to play, commentate
// or watch, saves their choices, then plays a short match between the two
// players. Commentary and predictions come in a later phase.
//
//	go run ./cmd/lobby -games 3
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/lobby"
	"github.com/devrei/hwatu-ai/engine/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "lobby:", err)
		os.Exit(1)
	}
}

func run() error {
	games := flag.Int("games", 3, "games in the match after the lobby")
	model := flag.String("model", "gpt-oss:20b", "Ollama model for every agent")
	dbPath := flag.String("db", "data/arena.db", "SQLite database file")
	seed := flag.Uint64("seed", 1, "lobby seed: decides the order agents are asked")
	flag.Parse()

	ctx := context.Background()
	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
		return err
	}
	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	// Build every persona as an agent, and look up each one's record.
	client := agents.NewOllama()
	byName := map[string]*agents.Agent{}
	ids := map[string]int64{}
	records := map[string]string{}
	var choosers []lobby.Chooser
	for _, p := range agents.PersonaNames {
		a := agents.New(agents.Personas[p], *model, client)
		byName[a.Name()] = a
		choosers = append(choosers, a)
		if ids[a.Name()], err = db.Player(ctx, a.Name(), "agent"); err != nil {
			return err
		}
		if records[a.Name()], err = db.Record(ctx, a.Name()); err != nil {
			return err
		}
	}

	fmt.Println("The lobby is open...")
	result, err := lobby.Run(choosers, records, *seed)
	if err != nil {
		return err
	}
	for _, c := range result.Choices {
		note := ""
		if c.Drafted {
			note = " (drafted to fill a seat)"
		} else if c.Attempts > 1 && len(c.Tries) > 0 {
			first := c.Tries[0]
			note = fmt.Sprintf(" (first asked %q, refused: %s)", first.Asked, first.Problem)
		}
		fmt.Printf("  %-26s → %-11s %q%s\n", c.Name, c.Given, c.Reason, note)
	}

	rules := game.DefaultRules()
	tid, err := db.StartTournament(ctx, rules, fmt.Sprintf("lobby match (seed %d)", *seed))
	if err != nil {
		return err
	}
	if err := db.SaveLobby(ctx, tid, ids, result); err != nil {
		return err
	}

	a, b := byName[result.Players[0]], byName[result.Players[1]]
	fmt.Printf("\nMatch: %s vs %s, %d games\n", a.Name(), b.Name(), *games)
	_, _, err = arena.Tournament(*games, rules, a, b, func(rec arena.Record) error {
		_, err := db.SaveGame(ctx, tid, [2]int64{ids[rec.Seats[0]], ids[rec.Seats[1]]}, rec)
		w := "nagari"
		if rec.Result.Winner >= 0 {
			w = fmt.Sprintf("%s wins %d points", rec.Seats[rec.Result.Winner], rec.Result.Points)
		}
		fmt.Printf("  game (seed %d): %s\n", rec.Seed, w)
		return err
	})
	if err != nil {
		return err
	}
	if err := db.FinishTournament(ctx, tid); err != nil {
		return err
	}
	fmt.Printf("\nSaved as tournament %d in %s\n", tid, *dbPath)
	return nil
}

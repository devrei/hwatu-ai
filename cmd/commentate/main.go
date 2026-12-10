// Command commentate has an AI commentator narrate a saved game in English
// and Korean. The game is verified first; every line is fact-checked against
// the game's events, and the whole run (dropped lines too) is saved.
//
//	go run ./cmd/commentate -game 658
//	go run ./cmd/commentate -game 658 -commentator chatterbox
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"hwatu-ai/agents"
	"hwatu-ai/commentary"
	"hwatu-ai/lobby"
	"hwatu-ai/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "commentate:", err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := flag.String("db", "data/arena.db", "SQLite database file")
	gameID := flag.Int64("game", 0, "game to commentate")
	who := flag.String("commentator", "", "persona to commentate; empty means the lobby's choice")
	model := flag.String("model", "gpt-oss:20b", "Ollama model")
	flag.Parse()
	if *gameID == 0 {
		return fmt.Errorf("choose a game with -game (list them with go run ./cmd/replay)")
	}

	ctx := context.Background()
	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	r, err := db.LoadReplay(ctx, *gameID)
	if err != nil {
		return err
	}
	if *who == "" {
		*who = "chatterbox"
		for _, c := range r.Lobby {
			if c.Given == lobby.Commentator {
				*who = commentary.ShortName(c.Name)
			}
		}
	}
	commentator, ok := agents.Personas[*who]
	if !ok {
		return fmt.Errorf("no persona %q", *who)
	}
	var players [2]agents.Persona
	for i, seat := range r.Seats {
		players[i] = persona(commentary.ShortName(seat))
	}

	beats, err := commentary.Beats(r.Rules, r.Record())
	if err != nil {
		return fmt.Errorf("game %d: %w", *gameID, err)
	}
	fmt.Printf("%s commentates %s vs %s: %d moments...\n", commentator.Name, players[0].Name, players[1].Name, len(beats))
	c, err := commentary.Commentate(ctx, agents.NewOllama(), *model, commentator, players, beats)
	if err != nil {
		return err
	}
	if _, err := db.SaveCommentary(ctx, *gameID, c); err != nil {
		return err
	}
	counts := map[commentary.Status]int{}
	for _, l := range c.Results {
		counts[l.Status]++
		fmt.Printf("\n[%s · %s]\n", l.Beat, l.Status)
		if l.Status == commentary.Dropped {
			fmt.Printf("  (dropped: %v)\n", l.Problems)
			continue
		}
		fmt.Printf("  %s\n  %s\n", l.En, l.Ko)
	}
	var ms int64
	for _, call := range c.Calls {
		ms += call.Ms
	}
	fmt.Printf("\n%d ok, %d rewritten, %d dropped · %d model calls, %.0f s · saved\n",
		counts[commentary.OK], counts[commentary.Rewritten], counts[commentary.Dropped], len(c.Calls), float64(ms)/1000)
	return nil
}

// persona finds an agent's persona; bots get a one-line description.
func persona(name string) agents.Persona {
	if p, ok := agents.Personas[name]; ok {
		return p
	}
	return agents.Persona{Name: name, Korean: name, About: "A simple rule-based bot, not an AI agent."}
}

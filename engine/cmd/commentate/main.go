// Command commentate has an AI commentator narrate a saved game in English
// and Korean. The game is verified first; every line is fact-checked against
// the game's events, and the whole run (dropped lines too) is saved.
//
//	go run ./cmd/commentate -game 658
//	go run ./cmd/commentate -game 658 -commentator chatterbox
//	go run ./cmd/commentate -match 7     # every game of the match that has none yet
//	go run ./cmd/commentate -match 7 -redo -judge ""   # all games again, without the judge
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/commentary"
	"github.com/devrei/hwatu-ai/engine/lobby"
	"github.com/devrei/hwatu-ai/engine/store"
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
	match := flag.Int64("match", -1, "tournament whose games without commentary get some; 0 means the latest")
	judge := flag.String("judge", "gpt-oss:20b", `model that checks each line against its facts; "" for none`)
	effort := flag.String("judge-effort", "high", "judge reasoning effort: low, medium or high (high is slow but catches more)")
	redo := flag.Bool("redo", false, "with -match, narrate games that already have commentary again")
	flag.Parse()
	cfg := commentary.Config{Chat: agents.NewOllama(), Model: *model, JudgeModel: *judge, JudgeEffort: *effort}

	ctx := context.Background()
	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if *match < 0 {
		if *gameID == 0 {
			return fmt.Errorf("choose -game or -match (list games with go run ./cmd/replay)")
		}
		return commentate(ctx, db, *gameID, *who, cfg)
	}
	tid := *match
	if tid == 0 {
		if tid, err = db.LatestTournament(ctx); err != nil {
			return err
		}
	}
	games, err := db.Games(ctx, tid)
	if err != nil {
		return err
	}
	for _, g := range games {
		if _, done, err := db.LatestCommentary(ctx, g.ID); err != nil {
			return err
		} else if done && !*redo {
			fmt.Printf("game %d already has commentary\n", g.ID)
			continue
		}
		if err := commentate(ctx, db, g.ID, *who, cfg); err != nil {
			return fmt.Errorf("game %d: %w", g.ID, err)
		}
	}
	return nil
}

// commentate narrates one game, prints the lines and saves the run.
func commentate(ctx context.Context, db *store.Store, gameID int64, who string, cfg commentary.Config) error {
	r, err := db.LoadReplay(ctx, gameID)
	if err != nil {
		return err
	}
	if who == "" {
		who = "chatterbox"
		for _, c := range r.Lobby {
			if c.Given == lobby.Commentator {
				who = commentary.ShortName(c.Name)
			}
		}
	}
	commentator, ok := agents.Personas[who]
	if !ok {
		return fmt.Errorf("no persona %q", who)
	}
	var players [2]agents.Persona
	for i, seat := range r.Seats {
		players[i] = persona(commentary.ShortName(seat))
	}

	beats, err := commentary.Beats(r.Rules, r.Record())
	if err != nil {
		return fmt.Errorf("game %d: %w", gameID, err)
	}
	fmt.Printf("\n=== game %d: %s commentates %s vs %s: %d moments...\n", gameID, commentator.Name, players[0].Name, players[1].Name, len(beats))
	c, err := commentary.Commentate(ctx, cfg, commentator, players, beats)
	if err != nil {
		return err
	}
	if _, err := db.SaveCommentary(ctx, gameID, c); err != nil {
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
		if l.Status == commentary.Rewritten {
			fmt.Printf("  (first draft failed: %v)\n", l.Problems)
		}
		fmt.Printf("  %s\n  %s\n", l.En, l.Ko)
	}
	var ms int64
	for _, call := range append(c.Calls, c.JudgeCalls...) {
		ms += call.Ms
	}
	fmt.Printf("\n%d ok, %d rewritten, %d dropped · %d writer + %d judge calls, %.0f s · saved\n",
		counts[commentary.OK], counts[commentary.Rewritten], counts[commentary.Dropped],
		len(c.Calls), len(c.JudgeCalls), float64(ms)/1000)
	return nil
}

// persona finds an agent's persona; bots get a one-line description.
func persona(name string) agents.Persona {
	if p, ok := agents.Personas[name]; ok {
		return p
	}
	return agents.Persona{Name: name, Korean: name, About: "A simple rule-based bot, not an AI agent."}
}

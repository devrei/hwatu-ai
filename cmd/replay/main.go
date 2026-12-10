// Command replay exports one saved game as a JSON file for the web replay
// viewer. Before writing, it replays the recorded answers through the engine
// and refuses to export if the result differs from what was saved.
//
//	go run ./cmd/replay                       # list the latest tournament's games
//	go run ./cmd/replay -game 12 -out replays/gogo-vs-imo.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"hwatu-ai/arena"
	"hwatu-ai/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "replay:", err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := flag.String("db", "data/arena.db", "SQLite database file")
	gameID := flag.Int64("game", 0, "game to export; 0 lists the games instead")
	tournament := flag.Int64("tournament", 0, "tournament to list; 0 means the latest")
	out := flag.String("out", "", "JSON file to write; empty prints to the screen")
	flag.Parse()

	ctx := context.Background()
	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if *gameID == 0 {
		return list(ctx, db, *tournament)
	}
	r, err := db.LoadReplay(ctx, *gameID)
	if err != nil {
		return err
	}
	if len(r.Decisions) == 0 {
		return fmt.Errorf("game %d has no saved decisions: it was played before decisions were recorded", *gameID)
	}
	if err := arena.Verify(r.Rules, r.Record()); err != nil {
		return fmt.Errorf("game %d does not replay to its saved result: %w", *gameID, err)
	}
	explained := 0
	for _, d := range r.Decisions {
		if d.Why != nil && len(d.Why.Attempts) > 0 {
			explained++
		}
	}
	if explained == 0 {
		fmt.Fprintln(os.Stderr, "note: no model replies in this game (bots only)")
	}

	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if *out == "" {
		_, err = os.Stdout.Write(b)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("Verified and wrote %s: %d events, %d decisions (%d with model replies)\n",
		*out, len(r.Events), len(r.Decisions), explained)
	return nil
}

func list(ctx context.Context, db *store.Store, tid int64) error {
	var err error
	if tid == 0 {
		if tid, err = db.LatestTournament(ctx); err != nil {
			return err
		}
	}
	games, err := db.Games(ctx, tid)
	if err != nil {
		return err
	}
	fmt.Printf("Tournament %d:\n", tid)
	for _, g := range games {
		res := "nagari"
		if g.Winner >= 0 {
			res = fmt.Sprintf("%s wins %d points", g.Seats[g.Winner], g.Points)
		}
		fmt.Printf("  game %-4d seed %-3d %s vs %s: %s\n", g.ID, g.Seed, g.Seats[0], g.Seats[1], res)
	}
	return nil
}

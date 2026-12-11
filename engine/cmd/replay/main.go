// Command replay exports saved games as JSON for the web replay viewer:
// one game, or a whole match (the lobby and every game). Before writing, it
// replays the recorded answers through the engine and refuses to export a
// game whose result differs from what was saved.
//
//	go run ./cmd/replay                       # list the latest tournament's games
//	go run ./cmd/replay -game 12 -out ../replays/gogo-vs-imo.json
//	go run ./cmd/replay -match 7              # whole scene, to data/scenes/ (not committed)
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/store"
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
	out := flag.String("out", "", "JSON file to write; empty prints to the screen (a match goes to data/scenes/)")
	match := flag.Int64("match", -1, "tournament to export whole, lobby and every game; 0 means the latest")
	flag.Parse()

	ctx := context.Background()
	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if *match >= 0 {
		return exportMatch(ctx, db, *match, *out)
	}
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
	frames, err := arena.Frames(r.Rules, r.Record()) // verifies the game too
	if err != nil {
		return fmt.Errorf("game %d does not replay to its saved result: %w", *gameID, err)
	}
	r.Frames = frames
	explained := 0
	for _, d := range r.Decisions {
		if d.Why != nil && len(d.Why.Attempts) > 0 {
			explained++
		}
	}
	if explained == 0 {
		fmt.Fprintln(os.Stderr, "note: no model replies in this game (bots only)")
	}

	if *out == "" {
		b, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(append(b, '\n'))
		return err
	}
	if err := writeJSON(*out, r); err != nil {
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

// exportMatch writes a whole tournament: the lobby, then every verified game.
func exportMatch(ctx context.Context, db *store.Store, tid int64, out string) error {
	var err error
	if tid == 0 {
		if tid, err = db.LatestTournament(ctx); err != nil {
			return err
		}
	}
	m, err := db.LoadMatch(ctx, tid)
	if err != nil {
		return err
	}
	if len(m.Games) == 0 {
		return fmt.Errorf("tournament %d has no games", tid)
	}
	narrated := 0
	for i, g := range m.Games {
		if len(g.Decisions) == 0 {
			return fmt.Errorf("game %d has no saved decisions: it was played before decisions were recorded", g.GameID)
		}
		frames, err := arena.Frames(g.Rules, g.Record()) // verifies the game too
		if err != nil {
			return fmt.Errorf("game %d does not replay to its saved result: %w", g.GameID, err)
		}
		m.Games[i].Frames = frames
		if g.Commentary != nil {
			narrated++
		} else {
			fmt.Fprintf(os.Stderr, "note: game %d has no commentary (go run ./cmd/commentate -match %d)\n", g.GameID, tid)
		}
	}
	if out == "" {
		out = filepath.Join("data", "scenes", fmt.Sprintf("match-%d.json", tid))
	}
	if err := writeJSON(out, m); err != nil {
		return err
	}
	fmt.Printf("Verified and wrote %s: lobby of %d, %d games (%d with commentary)\n", out, len(m.Lobby), len(m.Games), narrated)
	return nil
}

// writeJSON writes v as indented JSON, creating the folder if needed.
func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

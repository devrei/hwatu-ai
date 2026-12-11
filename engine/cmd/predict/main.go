// Command predict asks the lobby's spectators who will win a saved game,
// before it starts and right after each go call, then scores the forecasts
// against the real result (Brier score: 0 is perfect, 0.25 is a coin toss).
//
//	go run ./cmd/predict -game 658
//	go run ./cmd/predict -match 7
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/commentary"
	"github.com/devrei/hwatu-ai/engine/lobby"
	"github.com/devrei/hwatu-ai/engine/spectate"
	"github.com/devrei/hwatu-ai/engine/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "predict:", err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := flag.String("db", "data/arena.db", "SQLite database file")
	gameID := flag.Int64("game", 0, "game whose spectators predict")
	match := flag.Int64("match", -1, "tournament whose games get predictions; 0 means the latest")
	model := flag.String("model", "gpt-oss:20b", "Ollama model")
	redo := flag.Bool("redo", false, "with -match, ask again for games that already have predictions")
	flag.Parse()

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
		return predict(ctx, db, *gameID, *model)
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
		if ps, err := db.Predictions(ctx, g.ID); err != nil {
			return err
		} else if len(ps) > 0 && !*redo {
			fmt.Printf("game %d already has predictions\n", g.ID)
			continue
		}
		if err := predict(ctx, db, g.ID, *model); err != nil {
			return fmt.Errorf("game %d: %w", g.ID, err)
		}
	}
	return nil
}

func predict(ctx context.Context, db *store.Store, gameID int64, model string) error {
	r, err := db.LoadReplay(ctx, gameID)
	if err != nil {
		return err
	}
	var spectators []agents.Persona
	for _, c := range r.Lobby {
		if c.Given == lobby.Spectator {
			if p, ok := agents.Personas[commentary.ShortName(c.Name)]; ok {
				spectators = append(spectators, p)
			}
		}
	}
	if len(spectators) == 0 {
		return fmt.Errorf("the lobby had no AI spectators")
	}
	var players [2]agents.Persona
	names := [2]string{}
	for i, seat := range r.Seats {
		names[i] = commentary.ShortName(seat)
		p, ok := agents.Personas[names[i]]
		if !ok {
			return fmt.Errorf("%s is not an AI persona", names[i])
		}
		players[i] = p
	}
	beats, err := commentary.Beats(r.Rules, r.Record())
	if err != nil {
		return err
	}
	moments := spectate.Moments(beats, names)
	winner := ""
	if r.Result.Winner >= 0 {
		winner = names[r.Result.Winner]
	}

	fmt.Printf("\n=== game %d: %s vs %s · %d spectators · %d moments · %s won\n",
		gameID, names[0], names[1], len(spectators), len(moments), orNagari(winner))
	client := agents.NewOllama()
	var all []spectate.Prediction
	for _, m := range moments {
		fmt.Printf("\n[%s]\n", m.Label)
		for _, s := range spectators {
			p := spectate.Predict(ctx, client, model, s, players, m)
			all = append(all, p)
			if p.Winner == "" {
				fmt.Printf("  %-10s no valid answer (%s)\n", s.Name, p.Tries[len(p.Tries)-1].Problem)
				continue
			}
			score, _ := spectate.Brier(p, winner)
			fmt.Printf("  %-10s %-5s %3.0f%%  Brier %.2f  %q\n", s.Name, p.Winner, p.Confidence*100, score, p.Reason)
		}
	}
	if err := db.SavePredictions(ctx, gameID, model, all); err != nil {
		return err
	}

	// Average Brier per spectator over this game, best first.
	sum, n := map[string]float64{}, map[string]int{}
	for _, p := range all {
		if score, ok := spectate.Brier(p, winner); ok {
			sum[p.Spectator] += score
			n[p.Spectator]++
		}
	}
	var order []string
	for s := range n {
		order = append(order, s)
	}
	slices.SortFunc(order, func(a, b string) int {
		if d := sum[a]/float64(n[a]) - sum[b]/float64(n[b]); d < 0 {
			return -1
		} else if d > 0 {
			return 1
		}
		return 0
	})
	fmt.Println("\nAverage Brier this game (lower is better):")
	for _, s := range order {
		fmt.Printf("  %-10s %.3f over %d forecasts\n", s, sum[s]/float64(n[s]), n[s])
	}
	return nil
}

func orNagari(w string) string {
	if w == "" {
		return "nobody (nagari)"
	}
	return w
}

// Command arena runs a tournament between two players, saves every game to
// SQLite, and prints the standings read back from the database.
//
//	go run ./cmd/arena -games 1000 -a greedy -b random
//	go run ./cmd/arena -games 4 -a halmeoni -b greedy -model gpt-oss:20b
//	go run ./cmd/arena -games 4 -a professor -b greedy -tools   # the agent may call tools
package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/store"
)

// agentConfig is shared by every AI player in one run.
type agentConfig struct {
	model  string
	strict bool
	tools  bool
	client *agents.Ollama
}

func player(name string, seed uint64, cfg agentConfig) (arena.Player, string, error) {
	switch name {
	case "random":
		return arena.NewRandom(seed), "bot", nil
	case "greedy":
		return arena.Greedy{}, "bot", nil
	}
	if p, ok := agents.Personas[name]; ok {
		a := agents.New(p, cfg.model, cfg.client)
		a.Strict = cfg.strict
		a.Tools = cfg.tools
		return a, "agent", nil
	}
	return nil, "", fmt.Errorf("unknown player %q (try random, greedy or one of %s)", name, strings.Join(agents.PersonaNames, ", "))
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "arena:", err)
		os.Exit(1)
	}
}

// run holds the real work so every error can simply be returned.
func run() error {
	games := flag.Int("games", 1000, "number of games")
	aName := flag.String("a", "greedy", "first player")
	bName := flag.String("b", "random", "second player")
	dbPath := flag.String("db", "data/arena.db", "SQLite database file")
	note := flag.String("note", "", "note saved with the tournament")
	model := flag.String("model", "gpt-oss:20b", "Ollama model for AI players")
	strict := flag.Bool("strict", false, "constrain AI answers to legal moves with a JSON schema")
	tools := flag.Bool("tools", false, "give AI players tools (unseen cards, move preview, pile points); they answer by calling play_move")
	flag.Parse()
	cfg := agentConfig{model: *model, strict: *strict, tools: *tools, client: agents.NewOllama()}

	if *aName == *bName {
		return fmt.Errorf("players need different names; got %q twice", *aName)
	}
	a, aKind, err := player(*aName, 1, cfg)
	if err != nil {
		return err
	}
	b, bKind, err := player(*bName, 2, cfg)
	if err != nil {
		return err
	}
	kinds := map[string]string{a.Name(): aKind, b.Name(): bKind}

	ctx := context.Background()
	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
		return err
	}
	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	ids := map[string]int64{}
	for _, p := range []arena.Player{a, b} {
		if ids[p.Name()], err = db.Player(ctx, p.Name(), kinds[p.Name()]); err != nil {
			return err
		}
	}
	rules := game.DefaultRules()
	tid, err := db.StartTournament(ctx, rules, *note)
	if err != nil {
		return err
	}
	played := 0
	_, _, err = arena.Tournament(*games, rules, a, b, func(rec arena.Record) error {
		_, err := db.SaveGame(ctx, tid, [2]int64{ids[rec.Seats[0]], ids[rec.Seats[1]]}, rec)
		played++
		if aKind == "agent" || bKind == "agent" {
			fmt.Printf("game %d/%d done\n", played, *games)
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := db.FinishTournament(ctx, tid); err != nil {
		return err
	}

	standings, err := db.Standings(ctx, tid)
	if err != nil {
		return err
	}
	fmt.Printf("Tournament %d saved to %s\n\n", tid, *dbPath)
	fmt.Printf("%-24s %6s %6s %6s %7s %8s %8s\n", "player", "wins", "losses", "nagari", "win %", "net pts", "illegal")
	for _, s := range standings {
		fmt.Printf("%-24s %6d %6d %6d %6.1f%% %8d %8d\n",
			s.Name, s.Wins, s.Losses, s.Nagari, 100*float64(s.Wins)/float64(s.Games), s.Net(), s.Illegal)
	}
	for _, p := range []arena.Player{a, b} {
		if ag, ok := p.(*agents.Agent); ok { // type assertion: is this Player an *Agent?
			st := ag.Stats
			fmt.Printf("\n%s: %d decisions, %d retries, %d bad JSON, %d unknown moves, %d failed, %d errors, %.1fs per decision\n",
				ag.Name(), st.Decisions, st.Retries, st.BadJSON, st.UnknownMove, st.Failed, st.Errors,
				st.Thinking.Seconds()/float64(max(st.Decisions, 1)))
			if len(st.ToolCalls) > 0 {
				names := slices.Sorted(maps.Keys(st.ToolCalls))
				fmt.Print("tool calls:")
				for _, n := range names {
					fmt.Printf(" %s %d", n, st.ToolCalls[n])
				}
				fmt.Printf(" · %d moves written as text instead\n", st.TextAnswers)
			}
		}
	}
	return nil
}

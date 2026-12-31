package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/devrei/hwatu-ai/engine/bridge"
	"github.com/devrei/hwatu-ai/engine/shell"
	"github.com/devrei/hwatu-ai/engine/store"
	"github.com/devrei/hwatu-ai/engine/tsgen"
)

func TestTheFileIsUpToDate(t *testing.T) {
	want, err := File()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(repo(), Out))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is out of date: run go run ./cmd/tsgen (in engine/)", Out)
	}
}

// valid marshals v as the website gets it and checks it against its type.
func valid(t *testing.T, c tsgen.Config, v any, what string) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := tsgen.Validate(c, reflect.TypeOf(v), b); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

func config(t *testing.T) tsgen.Config {
	t.Helper()
	c, err := Config()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Whole games through both of the website's ways in, from either seat, so
// every answer the types describe is checked as JSON, not just declared.
func TestTheEnginesAnswersMatchTheTypes(t *testing.T) {
	c := config(t)
	for seed := range uint64(6) {
		goFirst := seed%2 == 0
		g, st := bridge.NewGame(seed, goFirst)
		valid(t, c, st, "new game")
		for i := 0; !st.Over; i++ {
			var err error
			if st, err = g.Play("m1"); err != nil {
				t.Fatal(err)
			}
			valid(t, c, st, "after a move")
		}

		s := shell.New()
		valid(t, c, s.Run("help"), "help before a game")
		deal := "new 7"
		if !goFirst {
			deal += " second"
		}
		r := s.Run(deal)
		valid(t, c, r, "new")
		for _, line := range []string{"unseen", "scoreif m1", "pile", "card 08-bright", "month 3", "nonsense"} {
			valid(t, c, s.Run(line), line)
		}
		for !r.Over {
			r = s.Run("m1")
			valid(t, c, r, "a move")
		}
		valid(t, c, s.Run("m1"), "a move after the end")
		valid(t, c, s.Run("quit"), "quit")
	}
	for _, card := range bridge.Deck() {
		valid(t, c, card, "a deck card")
	}
	p, err := bridge.Score([]string{"01-bright", "03-bright", "08-bright", "01-ribbon"})
	if err != nil {
		t.Fatal(err)
	}
	valid(t, c, p, "a score")
}

func TestTheReplaysMatchTheTypes(t *testing.T) {
	c := config(t)
	files, err := filepath.Glob(filepath.Join(repo(), "replays", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no replays: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := tsgen.Validate(c, tsgen.Of[store.Replay](), b); err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
		}
	}
}

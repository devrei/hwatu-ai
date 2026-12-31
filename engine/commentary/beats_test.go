package commentary

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
)

// recorded loads the first real replay in the repo, so the test uses a game
// that gpt-oss:20b actually played.
func recorded(t *testing.T) (game.Rules, arena.Record) {
	t.Helper()
	b, err := os.ReadFile("../../replays/2026-12-10-gogo-vs-imo.json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Rules     game.Rules
		Seed      uint64
		Seats     [2]string
		Result    game.Result
		Illegal   [2]int
		Events    []game.Event
		Decisions []arena.Decision
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r.Rules, arena.Record{Seed: r.Seed, Seats: r.Seats, Result: r.Result, Illegal: r.Illegal, Events: r.Events, Decisions: r.Decisions}
}

func TestBeatsOfTheRecordedGame(t *testing.T) {
	rules, rec := recorded(t)
	beats, err := Beats(rules, rec)
	if err != nil {
		t.Fatal(err)
	}
	all := ""
	for _, b := range beats {
		all += strings.Join(b.Facts, " ") + "\n"
	}
	// What really happened: gogo swept and called go twice (7 and 8 points),
	// imo swept and stopped at 8, and go-bak doubled 8 to 16.
	for _, want := range []string{
		"gogo called go (고) at 7 points: go number 1",
		"gogo called go (고) at 8 points: go number 2",
		"imo called stop (스톱) at 8 points",
		"imo won. gogo pays 16 points (8 points",
		"Go-bak (고박): gogo had called go and then lost",
		"gogo swept the table clean",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing fact %q in:\n%s", want, all)
		}
	}
	var goAt [][2]int
	for _, b := range beats {
		if slices.Contains(b.Kinds, "go") {
			goAt = append(goAt, b.Scores)
		}
	}
	if len(goAt) != 2 || goAt[0] != [2]int{7, 0} || goAt[1] != [2]int{8, 3} {
		t.Errorf("scores when gogo called go: %v", goAt)
	}
	last := beats[len(beats)-1]
	if !slices.Contains(last.Terms, "go-bak") || !slices.Contains(last.Numbers, 16) {
		t.Errorf("result beat %+v", last)
	}
	for i := 1; i < len(beats); i++ {
		if beats[i].EventSeq <= beats[i-1].EventSeq {
			t.Errorf("beats out of order at %d", i)
		}
	}
}

func TestBeatsRefuseAnEditedGame(t *testing.T) {
	rules, rec := recorded(t)
	rec.Result.Points = 99
	if _, err := Beats(rules, rec); err == nil {
		t.Error("an edited game should not get commentary")
	}
}

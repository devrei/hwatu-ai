package table

import (
	"math/rand/v2"
	"testing"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
)

// TestGamesRunToTheEnd plays whole games from both seats with random moves,
// checking that the table only ever waits on the outside player.
func TestGamesRunToTheEnd(t *testing.T) {
	for seed := range uint64(20) {
		seat := int(seed % 2)
		tb := New(seed, game.DefaultRules(), "outside", arena.Greedy{}, seat)
		rng := rand.New(rand.NewPCG(seed, 1))
		for moves := 0; ; moves++ {
			if moves > 200 {
				t.Fatalf("seed %d: game never ended", seed)
			}
			_, legal := tb.Turn()
			if over, _, _ := tb.Result(); over {
				if legal != nil {
					t.Fatalf("seed %d: moves offered after the end", seed)
				}
				break
			}
			if len(legal) == 0 {
				t.Fatalf("seed %d: no moves while the game is on", seed)
			}
			events, err := tb.Play(legal[rng.IntN(len(legal))], &arena.Explanation{Reason: "random"})
			if err != nil {
				t.Fatal(err)
			}
			if len(events) == 0 || events[0].Player != seat {
				t.Fatalf("seed %d: events %+v do not start with my move", seed, events)
			}
		}
		if _, err := tb.Play(game.Move{Action: game.Stop}, nil); err != ErrGameOver {
			t.Errorf("seed %d: play after the end: %v", seed, err)
		}
		// The record must pass the same check as every arena game: replaying
		// its decisions through a fresh engine gives the same game.
		rec, ok := tb.Record()
		if !ok {
			t.Fatal("no record after the end")
		}
		if err := arena.Verify(tb.Rules(), rec); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if rec.Seats[seat] != "outside" || rec.Seats[1-seat] != "greedy" {
			t.Errorf("seats %v", rec.Seats)
		}
		for _, d := range rec.Decisions {
			if (d.Seat == seat) != (d.Why != nil && d.Why.Reason == "random") {
				t.Fatalf("seed %d: decision %+v has the wrong explanation", seed, d)
			}
		}
	}
}

func TestIllegalMoveIsRefused(t *testing.T) {
	tb := New(3, game.DefaultRules(), "outside", arena.Greedy{}, 0)
	before, _ := tb.Turn()
	if _, err := tb.Play(game.Move{Action: game.Play, Card: "not-a-card"}, nil); err == nil {
		t.Fatal("illegal move accepted")
	}
	if after, _ := tb.Turn(); len(after.Hand) != len(before.Hand) {
		t.Error("a refused move changed the game")
	}
	if _, ok := tb.Record(); ok {
		t.Error("a record before the end")
	}
}

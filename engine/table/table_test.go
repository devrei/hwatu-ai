package table

import (
	"math/rand/v2"
	"testing"

	"hwatu-ai/arena"
	"hwatu-ai/game"
)

// TestGamesRunToTheEnd plays whole games from both seats with random moves,
// checking that the table only ever waits on the outside player.
func TestGamesRunToTheEnd(t *testing.T) {
	for seed := range uint64(20) {
		seat := int(seed % 2)
		tb := New(seed, game.DefaultRules(), arena.Greedy{}, seat)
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
			events, err := tb.Play(legal[rng.IntN(len(legal))])
			if err != nil {
				t.Fatal(err)
			}
			if len(events) == 0 || events[0].Player != seat {
				t.Fatalf("seed %d: events %+v do not start with my move", seed, events)
			}
		}
		if _, err := tb.Play(game.Move{Action: game.Stop}); err != ErrGameOver {
			t.Errorf("seed %d: play after the end: %v", seed, err)
		}
	}
}

func TestIllegalMoveIsRefused(t *testing.T) {
	tb := New(3, game.DefaultRules(), arena.Greedy{}, 0)
	before, _ := tb.Turn()
	if _, err := tb.Play(game.Move{Action: game.Play, Card: "not-a-card"}); err == nil {
		t.Fatal("illegal move accepted")
	}
	if after, _ := tb.Turn(); len(after.Hand) != len(before.Hand) {
		t.Error("a refused move changed the game")
	}
}

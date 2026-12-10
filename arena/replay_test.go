package arena

import (
	"testing"

	"hwatu-ai/game"
)

func TestVerifyAcceptsTheRealGame(t *testing.T) {
	for seed := range uint64(20) {
		rec := Match(seed, game.DefaultRules(), [2]Player{Greedy{}, cheater{}})
		if err := Verify(game.DefaultRules(), rec); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
}

func TestVerifyCatchesAnEditedGame(t *testing.T) {
	rec := Match(3, game.DefaultRules(), [2]Player{Greedy{}, NewRandom(1)})
	// Pretend a different move was made at the first decision with a real choice.
	for i, d := range rec.Decisions {
		if len(d.Options) > 1 && d.Options[1] != d.Chosen {
			rec.Decisions[i].Chosen = d.Options[1]
			break
		}
	}
	if err := Verify(game.DefaultRules(), rec); err == nil {
		t.Error("an edited move was not noticed")
	}

	rec = Match(3, game.DefaultRules(), [2]Player{Greedy{}, NewRandom(1)})
	rec.Result.Points += 10 // a doctored score
	if err := Verify(game.DefaultRules(), rec); err == nil {
		t.Error("an edited score was not noticed")
	}
}

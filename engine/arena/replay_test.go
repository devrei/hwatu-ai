package arena

import (
	"testing"

	"github.com/devrei/hwatu-ai/engine/game"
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

func TestFramesFollowTheGame(t *testing.T) {
	for seed := range uint64(40) {
		checkFrames(t, Match(seed, game.DefaultRules(), [2]Player{Greedy{}, NewRandom(seed)}))
	}
}

func checkFrames(t *testing.T, rec Record) {
	t.Helper()
	frames, err := Frames(game.DefaultRules(), rec)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != len(rec.Decisions)+1 {
		t.Fatalf("%d frames for %d decisions", len(frames), len(rec.Decisions))
	}
	first, last := frames[0], frames[len(frames)-1]
	if len(first.Hands[0]) != 10 || len(first.Hands[1]) != 10 || len(first.Table) != 8 || first.DrawCount != 20 || first.EventSeq != 0 {
		t.Errorf("opening frame %+v", first)
	}
	if last.EventSeq != len(rec.Events) {
		t.Errorf("last frame at event %d of %d", last.EventSeq, len(rec.Events))
	}
	// All 48 cards are somewhere in every frame, never lost or doubled.
	for i, f := range frames {
		n := len(f.Hands[0]) + len(f.Hands[1]) + len(f.Table) + len(f.Piles[0]) + len(f.Piles[1]) + f.DrawCount
		if f.Flipped != "" {
			n++
		}
		if n != 48 {
			t.Fatalf("frame %d holds %d cards", i, n)
		}
	}
}

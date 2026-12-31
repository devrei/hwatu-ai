package arena

import (
	"testing"

	"github.com/devrei/hwatu-ai/engine/game"
)

// cheater always tries a move that was never offered, like a confused AI agent.
type cheater struct{}

func (cheater) Name() string { return "cheater" }
func (cheater) Choose(game.View, []game.Move) game.Move {
	return game.Move{Action: game.Play, Card: "01-bright", Target: "joker"}
}

func TestTournamentBookkeeping(t *testing.T) {
	a, b, _ := Tournament(200, game.DefaultRules(), Greedy{}, NewRandom(1), nil)
	for _, s := range []Stats{a, b} {
		if s.Games != 200 || s.Wins+s.Losses+s.Nagari != 200 {
			t.Errorf("%s: %+v does not add up", s.Name, s)
		}
	}
	if a.Wins != b.Losses || a.Net() != -b.Net() {
		t.Errorf("records disagree: %+v vs %+v", a, b)
	}
	if a.Wins <= b.Wins {
		t.Errorf("greedy should beat random: %+v vs %+v", a, b)
	}
}

func TestIllegalMovesAreCountedNotPlayed(t *testing.T) {
	c, r, _ := Tournament(20, game.DefaultRules(), cheater{}, NewRandom(1), nil)
	if c.Illegal == 0 || r.Illegal != 0 {
		t.Errorf("illegal counts: cheater %d, random %d", c.Illegal, r.Illegal)
	}
	if c.Wins+c.Losses+c.Nagari != 20 {
		t.Errorf("games did not finish: %+v", c)
	}
}

func TestViewHidesOpponentHand(t *testing.T) {
	g := game.New(3, game.DefaultRules())
	v := g.ViewFor(0)
	if len(v.Hand) != 10 || v.TheirHandCount != 10 || v.DrawCount != 20 {
		t.Errorf("view %+v", v)
	}
}

// talker explains every move, like an AI agent.
type talker struct{ Greedy }

func (talker) Name() string { return "talker" }
func (talker) Explain() *Explanation {
	return &Explanation{Model: "test", Reason: "biggest capture"}
}

func TestDecisionsAreLogged(t *testing.T) {
	rec := Match(5, game.DefaultRules(), [2]Player{talker{}, cheater{}})
	if len(rec.Decisions) == 0 {
		t.Fatal("no decisions logged")
	}
	illegal := [2]int{}
	last := -1
	for _, d := range rec.Decisions {
		if d.EventSeq < last || d.EventSeq > len(rec.Events) {
			t.Fatalf("event index %d out of order", d.EventSeq)
		}
		last = d.EventSeq
		if !d.Legal {
			illegal[d.Seat]++
		}
		if (d.Why != nil) != (d.Seat == 0) {
			t.Errorf("seat %d: explanation %v", d.Seat, d.Why)
		}
	}
	if illegal != rec.Illegal {
		t.Errorf("illegal per seat: decisions %v, record %v", illegal, rec.Illegal)
	}
}

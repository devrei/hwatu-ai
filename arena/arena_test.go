package arena

import (
	"testing"

	"hwatu-ai/game"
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

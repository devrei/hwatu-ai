package view

import (
	"strings"
	"testing"

	"github.com/devrei/hwatu-ai/engine/game"
)

func TestPromptShowsOnlyVisibleCards(t *testing.T) {
	g := game.New(5, game.DefaultRules())
	p := Situation(g.ViewFor(0), g.LegalMoves())
	for _, c := range g.ViewFor(1).Hand {
		if strings.Contains(p, c.ID+" (") {
			t.Errorf("prompt reveals opponent card %s", c.ID)
		}
	}
	if !strings.Contains(p, "m1:") {
		t.Error("prompt lists no moves")
	}
}

func TestEventLineTellsWhoFromTheSeat(t *testing.T) {
	e := game.Event{Player: 1, Kind: game.EvCapture, Cards: []string{"08-bright", "08-junk-1"}}
	if got, want := EventLine(e, 1, "greedy"), "you: capture 08-bright, 08-junk-1"; got != want {
		t.Errorf("own event: got %q, want %q", got, want)
	}
	if got, want := EventLine(game.Event{Player: 0, Kind: game.EvStop, Score: 9}, 1, "greedy"), "greedy: stop (score 9)"; got != want {
		t.Errorf("other's event: got %q, want %q", got, want)
	}
}

func TestResultText(t *testing.T) {
	if got := ResultText("", game.Result{Winner: -1}); got != "Game over: nagari, nobody won." {
		t.Errorf("nagari: got %q", got)
	}
	got := ResultText("you", game.Result{Points: 9, Base: 9})
	if !strings.HasPrefix(got, "Game over: you won 9 points (base 9") {
		t.Errorf("win: got %q", got)
	}
}

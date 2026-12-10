package view

import (
	"strings"
	"testing"

	"hwatu-ai/game"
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

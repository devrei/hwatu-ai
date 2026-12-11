package shell

import (
	"strings"
	"testing"
)

func run(t *testing.T, s *Shell, line string) Reply {
	t.Helper()
	r := s.Run(line)
	if r.Error {
		t.Fatalf("%q failed: %s", line, r.Text)
	}
	return r
}

func TestPlayAWholeGame(t *testing.T) {
	s := New()
	r := run(t, s, "new 470122617")
	if !strings.Contains(r.Text, "seed 470122617") || len(r.Moves) == 0 {
		t.Fatalf("deal: %q with %d moves", r.Text, len(r.Moves))
	}
	for moves := 0; len(r.Moves) > 0; moves++ {
		if moves > 40 {
			t.Fatal("the game never ended")
		}
		r = run(t, s, r.Moves[0].ID)
		if !strings.HasPrefix(r.Text, "What happened:") {
			t.Fatalf("move output: %q", r.Text)
		}
	}
	if !strings.Contains(r.Text, "Game over") {
		t.Errorf("last output: %q", r.Text)
	}
	if r := s.Run("m1"); !r.Error {
		t.Errorf("a move after the end was accepted: %q", r.Text)
	}
}

func TestSameSeedSameDeal(t *testing.T) {
	a, b := New().Run("new 7"), New().Run("NEW 7")
	if a.Text != b.Text {
		t.Error("the same seed dealt different games")
	}
}

func TestBotFirst(t *testing.T) {
	r := run(t, New(), "new 7 second")
	if !strings.Contains(r.Text, "What happened:\n  greedy: play") {
		t.Errorf("the bot's first move is missing: %q", r.Text)
	}
}

func TestLookUpsInAGame(t *testing.T) {
	s := New()
	run(t, s, "new 470122617") // hand holds 08-bright
	if r := run(t, s, "card 8-bright"); !strings.Contains(r.Text, "this game:  your hand") {
		t.Errorf("card: %q", r.Text)
	}
	if r := run(t, s, "unseen pampas"); !strings.Contains(r.Text, "08-bright (your hand)") {
		t.Errorf("unseen: %q", r.Text)
	}
	if r := run(t, s, "scoreif m2"); !strings.Contains(r.Text, "m2 captures:") {
		t.Errorf("scoreif: %q", r.Text)
	}
	if r := run(t, s, "pile bot"); !strings.HasPrefix(r.Text, "the bot's pile: 0 cards, 0 points, 7 more to stop") {
		t.Errorf("pile: %q", r.Text)
	}
	if r := run(t, s, "month black clover"); strings.Count(r.Text, "\n  04-") != 4 {
		t.Errorf("month: %q", r.Text)
	}
}

func TestScoreAnyPile(t *testing.T) {
	r := run(t, New(), "score 01-bright 03-bright 08-bright")
	if !strings.Contains(r.Text, "3 points") || !strings.Contains(r.Text, "brights 3") {
		t.Errorf("three brights: %q", r.Text)
	}
	if r := New().Run("score 01-bright 01-bright"); !r.Error {
		t.Error("a card named twice was scored")
	}
}

func TestMistakesAreExplained(t *testing.T) {
	s := New()
	for line, want := range map[string]string{
		"dance":     "unknown command",
		"m1":        "no game yet",
		"unseen 13": "a month is 1 to 12",
		"card 13-x": "no card",
	} {
		r := s.Run(line)
		if !r.Error || !strings.Contains(r.Text, want) {
			t.Errorf("%q: got %q, want an error with %q", line, r.Text, want)
		}
	}
	run(t, s, "new 1")
	if r := s.Run("m99"); !r.Error || !strings.Contains(r.Text, "not one of your moves") {
		t.Errorf("m99: %q", r.Text)
	}
}

func TestHelpAndQuit(t *testing.T) {
	s := New()
	if r := run(t, s, "help"); !strings.Contains(r.Text, "scoreif <move>") {
		t.Errorf("help: %q", r.Text)
	}
	if r := run(t, s, "exit"); !r.Quit {
		t.Error("exit did not quit")
	}
	if r := s.Run("   "); r.Error || r.Text != "" {
		t.Errorf("blank line: %+v", r)
	}
}

func TestRepliesCarryTheViewForDrawing(t *testing.T) {
	s := New()
	if r := run(t, s, "help"); r.View != nil {
		t.Error("a view before any deal")
	}
	r := run(t, s, "new 421362599")
	if r.View == nil || len(r.View.Hand) != 10 || r.View.TheirHandCount != 10 {
		t.Fatalf("view after the deal: %+v", r.View)
	}
	if m := r.Moves[0]; m.Move.Card != "02-ribbon" || m.Move.Target != "02-junk-2" {
		t.Errorf("first move: %+v", m)
	}
	// A look-up still reports the board, so the page never goes blank.
	if r := run(t, s, "card 01-bright"); r.View == nil || len(r.Moves) == 0 {
		t.Error("a look-up dropped the view")
	}
}

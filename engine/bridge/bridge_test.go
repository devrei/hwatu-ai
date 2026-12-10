package bridge

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDeck(t *testing.T) {
	d := Deck()
	if len(d) != 48 {
		t.Fatalf("%d cards", len(d))
	}
	perMonth := map[int]int{}
	for _, c := range d {
		perMonth[c.Month]++
		if c.MonthName == "" {
			t.Errorf("card %+v has no month name", c)
		}
		// The kind is spelled as in the id, which the web relies on.
		if !strings.HasPrefix(c.ID[3:], c.Kind) {
			t.Errorf("card %s has kind %q", c.ID, c.Kind)
		}
	}
	for m := 1; m <= 12; m++ {
		if perMonth[m] != 4 {
			t.Errorf("month %d has %d cards", m, perMonth[m])
		}
	}
}

func TestScore(t *testing.T) {
	// Three brights, one of them the rain bright, score 2, not 3.
	p, err := Score([]string{"01-bright", "03-bright", "12-bright"})
	if err != nil || p.Brights != 2 || p.Total != 2 {
		t.Errorf("rain brights: %+v %v", p, err)
	}
	for _, bad := range [][]string{{"01-bright", "01-bright"}, {"13-bright"}} {
		if _, err := Score(bad); err == nil {
			t.Errorf("%v scored", bad)
		}
	}
}

// TestGameHandsOverEveryEventOnce plays whole games from both seats by
// always taking the first move, as the page might.
func TestGameHandsOverEveryEventOnce(t *testing.T) {
	for seed := range uint64(6) {
		g, st := NewGame(seed, seed%2 == 0)
		if len(st.View.Hand) != 10 || st.View.Hand[0][2] != '-' {
			t.Fatalf("seed %d: hand %v", seed, st.View.Hand)
		}
		events := len(st.Events)
		for !st.Over {
			if len(st.Moves) == 0 || st.Moves[0].Text == "" {
				t.Fatalf("seed %d: moves %+v", seed, st.Moves)
			}
			if _, err := g.Tool("unseen_cards", json.RawMessage(`{"month":1}`)); err != nil {
				t.Fatal(err)
			}
			var err error
			if st, err = g.Play(st.Moves[0].ID); err != nil {
				t.Fatal(err)
			}
			events += len(st.Events)
		}
		if want := len(g.t.Events()); events != want {
			t.Errorf("seed %d: page got %d events, game has %d", seed, events, want)
		}
		if st.Result == nil || len(st.Moves) != 0 {
			t.Errorf("seed %d: end state %+v", seed, st)
		}
		b, err := json.Marshal(st)
		if err != nil || !strings.Contains(string(b), `"over":true`) {
			t.Errorf("JSON %s %v", b, err)
		}
	}
	g, _ := NewGame(1, true)
	if _, err := g.Play("m99"); err == nil {
		t.Error("m99 accepted")
	}
}

package view

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// replayTo rebuilds a game from its seed and the moves played so far. The
// game has no copy method, so this is how a test tries a move "what if".
func replayTo(t *testing.T, seed uint64, moves []game.Move) *game.Game {
	t.Helper()
	g := game.New(seed, game.DefaultRules())
	for _, m := range moves {
		if err := g.Apply(m); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func ids(cards []hwatu.Card) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.ID
	}
	return out
}

// TestToolsAgreeWithTheEngine plays random games and, at every decision,
// checks the tools against what the engine knows and does.
func TestToolsAgreeWithTheEngine(t *testing.T) {
	for seed := range uint64(5) {
		rng := rand.New(rand.NewPCG(seed, 9))
		var moves []game.Move
		g := game.New(seed, game.DefaultRules())
		for g.Phase() != game.Over {
			me := g.Turn()
			v := g.ViewFor(me)
			legal := g.LegalMoves()
			hidden := g.ViewFor(1 - me).Hand // the opponent's hand: never shown to me

			for month := 1; month <= 12; month++ {
				u := UnseenCards(v, month)
				if len(u.Seen)+len(u.Unseen) != 4 {
					t.Fatalf("month %d: %d seen + %d unseen", month, len(u.Seen), len(u.Unseen))
				}
				unseenText := strings.Join(u.Unseen, " ")
				for _, c := range hidden {
					if c.Month == month && !strings.Contains(unseenText, c.ID) {
						t.Fatalf("opponent's %s missing from unseen %v", c.ID, u.Unseen)
					}
				}
				for _, c := range v.Hand {
					if strings.Contains(unseenText, c.ID+" ") {
						t.Fatalf("my own %s listed as unseen", c.ID)
					}
				}
			}

			for _, m := range legal {
				p := ScoreIf(v, m)
				if len(p.Captures) == 0 {
					continue
				}
				after := replayTo(t, seed, moves)
				before := len(after.Events())
				if err := after.Apply(m); err != nil {
					t.Fatal(err)
				}
				// A flip of the same month (jjok, ppeok, ttadak) changes the
				// capture; score_if says so in its note, so skip those.
				flipSameMonth := false
				for _, e := range after.Events()[before:] {
					if e.Kind == game.EvJjok || e.Kind == game.EvPpeok || e.Kind == game.EvTtadak {
						flipSameMonth = true
					}
				}
				if flipSameMonth {
					continue
				}
				pile := ids(after.ViewFor(me).MyPile)
				for _, c := range p.Captures {
					id, _, _ := strings.Cut(c, " ")
					if !slices.Contains(pile, id) {
						t.Fatalf("seed %d move %+v: preview captures %s, pile %v", seed, m, id, pile)
					}
				}
			}

			b := Breakdown(v.MyPile, v.StopAt)
			if b.Total != v.MyScore {
				t.Fatalf("breakdown total %d, score %d", b.Total, v.MyScore)
			}

			m := legal[rng.IntN(len(legal))]
			if err := g.Apply(m); err != nil {
				t.Fatal(err)
			}
			moves = append(moves, m)
		}
	}
}

func TestRunToolErrorsAreForTheModel(t *testing.T) {
	g := game.New(5, game.DefaultRules())
	v, legal := g.ViewFor(0), g.LegalMoves()
	for _, c := range []struct{ name, args, want string }{
		{"unseen_cards", `{"month":13}`, "1 to 12"},
		{"score_if", `{"move":"m99"}`, "not one of the offered moves"},
		{"pile_breakdown", `{"player":"dealer"}`, `"me" or "opponent"`},
		{"peek_deck", `{}`, "no tool"},
	} {
		_, err := RunTool(c.name, json.RawMessage(c.args), v, legal)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s(%s): error %v, want %q", c.name, c.args, err, c.want)
		}
	}
	out, err := RunTool("unseen_cards", json.RawMessage(`{"month":3}`), v, legal)
	if err != nil || !strings.Contains(out, `"name":"cherry"`) {
		t.Errorf("unseen_cards: %s %v", out, err)
	}
}

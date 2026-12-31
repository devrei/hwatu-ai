package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/devrei/hwatu-ai/engine/hwatu"
)

func cards(t *testing.T, ids ...string) []hwatu.Card {
	t.Helper()
	out := []hwatu.Card{}
	for _, id := range ids {
		c, ok := hwatu.CardByID(id)
		if !ok {
			t.Fatalf("no card %s", id)
		}
		out = append(out, c)
	}
	return out
}

// setup builds an exact position. Tests in the same package may set private fields.
func setup(t *testing.T, hand0, table, draw []string) *Game {
	t.Helper()
	return &Game{
		rules: DefaultRules(),
		hands: [2][]hwatu.Card{cards(t, hand0...), cards(t, "12-animal")},
		table: cards(t, table...),
		draw:  cards(t, draw...),
		phase: PlayPhase,
		ppeok: map[int]bool{},
	}
}

func kinds(g *Game) []EventKind {
	var out []EventKind
	for _, e := range g.events {
		out = append(out, e.Kind)
	}
	return out
}

func total(g *Game) int {
	n := len(g.table) + len(g.draw)
	if g.phase == FlipChoice {
		n++ // the flipped card waits for the player's choice
	}
	for p := range 2 {
		n += len(g.hands[p]) + len(g.piles[p])
	}
	return n
}

func TestDeal(t *testing.T) {
	g := New(1, DefaultRules())
	if len(g.hands[0]) != 10 || len(g.hands[1]) != 10 || len(g.table) != 8 || len(g.draw) != 20 {
		t.Fatalf("bad deal: %d %d %d %d", len(g.hands[0]), len(g.hands[1]), len(g.table), len(g.draw))
	}
	if New(1, DefaultRules()).hands[0][0] != g.hands[0][0] {
		t.Error("same seed should deal the same game")
	}
}

// TestRandomGames plays many games with random legal moves and checks that
// no card is ever lost or duplicated and every game ends.
func TestRandomGames(t *testing.T) {
	for seed := range uint64(3000) {
		g := New(seed, DefaultRules())
		rng := rand.New(rand.NewPCG(seed, 1))
		for steps := 0; g.Phase() != Over; steps++ {
			if steps > 200 {
				t.Fatalf("seed %d: game did not end", seed)
			}
			moves := g.LegalMoves()
			if len(moves) == 0 {
				t.Fatalf("seed %d: no legal moves in phase %d", seed, g.Phase())
			}
			if err := g.Apply(moves[rng.IntN(len(moves))]); err != nil {
				t.Fatalf("seed %d: legal move rejected: %v", seed, err)
			}
			if n := total(g); n != 48 {
				t.Fatalf("seed %d: %d cards in play, want 48", seed, n)
			}
		}
	}
}

func TestIllegalMoveChangesNothing(t *testing.T) {
	g := New(7, DefaultRules())
	before := len(g.hands[0])
	for _, m := range []Move{{Action: Play, Card: "not-a-card"}, {Action: Stop}, {Action: Take, Target: "01-bright"}} {
		if err := g.Apply(m); !errors.Is(err, ErrIllegal) {
			t.Errorf("%+v: got %v, want ErrIllegal", m, err)
		}
	}
	if len(g.hands[0]) != before || len(g.events) != 0 {
		t.Error("illegal move changed the game")
	}
}

func TestSpecialEvents(t *testing.T) {
	tests := []struct {
		name              string
		hand, table, draw []string
		move              Move
		want              EventKind
		pile0, tableAfter int
	}{
		{"jjok", []string{"01-bright"}, []string{"05-junk-1"}, []string{"01-junk-1"},
			Move{Action: Play, Card: "01-bright"}, EvJjok, 2, 1},
		{"ppeok", []string{"01-bright"}, []string{"01-junk-1", "05-junk-1"}, []string{"01-junk-2"},
			Move{Action: Play, Card: "01-bright"}, EvPpeok, 0, 4},
		{"ttadak", []string{"01-bright"}, []string{"01-junk-1", "01-junk-2", "05-junk-1"}, []string{"01-ribbon"},
			Move{Action: Play, Card: "01-bright", Target: "01-junk-1"}, EvTtadak, 4, 1},
		{"sseul", []string{"01-bright"}, []string{"01-junk-1", "05-junk-1"}, []string{"05-junk-2", "06-junk-1"},
			Move{Action: Play, Card: "01-bright"}, EvSseul, 4, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := setup(t, tt.hand, tt.table, tt.draw)
			if err := g.Apply(tt.move); err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(kinds(g), tt.want) {
				t.Errorf("events %v do not include %s", kinds(g), tt.want)
			}
			if len(g.piles[0]) != tt.pile0 || len(g.table) != tt.tableAfter {
				t.Errorf("pile %d table %d, want %d and %d", len(g.piles[0]), len(g.table), tt.pile0, tt.tableAfter)
			}
		})
	}
}

func TestStealTakesSingleJunkFirst(t *testing.T) {
	g := setup(t, []string{"01-bright"}, []string{"05-junk-1"}, []string{"01-junk-1", "06-junk-1"})
	g.piles[1] = cards(t, "11-double-junk", "02-junk-1")
	if err := g.Apply(Move{Action: Play, Card: "01-bright"}); err != nil { // jjok
		t.Fatal(err)
	}
	if len(g.piles[1]) != 1 || g.piles[1][0].ID != "11-double-junk" {
		t.Errorf("opponent pile %v, want only the double junk left", g.piles[1])
	}
}

func TestFlipChoice(t *testing.T) {
	g := setup(t, []string{"03-bright"}, []string{"01-junk-1", "01-junk-2"}, []string{"01-ribbon", "06-junk-1"})
	if err := g.Apply(Move{Action: Play, Card: "03-bright"}); err != nil {
		t.Fatal(err)
	}
	if g.Phase() != FlipChoice || len(g.LegalMoves()) != 2 {
		t.Fatalf("phase %d moves %v, want a choice of two", g.Phase(), g.LegalMoves())
	}
	if err := g.Apply(Move{Action: Take, Target: "01-junk-2"}); err != nil {
		t.Fatal(err)
	}
	if len(g.piles[0]) != 2 || g.table[0].ID != "01-junk-1" {
		t.Errorf("pile %v table %v", g.piles[0], g.table)
	}
}

func TestStopAndMultipliers(t *testing.T) {
	// Player 0 already holds four brights (4 points) and three ribbons of the
	// red poem set (3 points). Capturing anything reaches 7, offering go/stop.
	g := setup(t, []string{"05-junk-1"}, []string{"05-junk-2", "06-junk-1"}, []string{"07-junk-1", "08-junk-1"})
	g.piles[0] = cards(t, "01-bright", "03-bright", "08-bright", "11-bright", "01-ribbon", "02-ribbon", "03-ribbon")
	if err := g.Apply(Move{Action: Play, Card: "05-junk-1"}); err != nil {
		t.Fatal(err)
	}
	if g.Phase() != GoStop {
		t.Fatalf("phase %d, want GoStop", g.Phase())
	}
	if err := g.Apply(Move{Action: Stop}); err != nil {
		t.Fatal(err)
	}
	r := g.Result()
	// Base 7, loser has no brights: 광박 doubles to 14. No junk points, so no 피박.
	if r.Winner != 0 || r.Base != 7 || !r.GwangBak || r.PiBak || r.Points != 14 {
		t.Errorf("result %+v", r)
	}
}

// The winner's September animal is read whichever way pays more. Here both
// readings make 7, but only reading it as double junk scores junk, which
// brings 피박 against a loser with little junk: 7 doubles to 14.
func TestSwingReadForTheBetterPayment(t *testing.T) {
	g := setup(t, nil, nil, nil)
	g.piles[0] = cards(t,
		"01-bright", "03-bright", "08-bright", // 3 points
		"01-ribbon", "02-ribbon", "03-ribbon", // red poem: 3 points
		"05-animal", "06-animal", "07-animal", "10-animal", "09-animal", // 5 animals with the cup: 1 point
		"01-junk-1", "01-junk-2", "02-junk-1", "02-junk-2", "03-junk-1", "03-junk-2", "04-junk-1", "04-junk-2") // 8 junk
	g.piles[1] = cards(t, "11-bright", "05-junk-1", "05-junk-2", "06-junk-1", "06-junk-2", "07-junk-1")
	g.end(0)
	r := g.Result()
	if r.Base != 7 || !r.PiBak || r.Points != 14 {
		t.Errorf("result %+v, want base 7 with 피박 for 14", r)
	}
}

// A losing player may count September's animal as double junk to escape 피박:
// six junk and the cup make eight, above the limit of seven.
func TestLoserCountsSwingAsJunk(t *testing.T) {
	g := setup(t, nil, nil, nil)
	g.piles[0] = cards(t, "01-bright", "03-bright", "08-bright",
		"01-junk-1", "01-junk-2", "02-junk-1", "02-junk-2", "03-junk-1", "03-junk-2", "04-junk-1", "04-junk-2", "05-junk-1", "05-junk-2")
	g.piles[1] = cards(t, "11-bright", "09-animal", "06-junk-1", "06-junk-2", "07-junk-1", "07-junk-2", "10-junk-1", "10-junk-2")
	g.end(0)
	if r := g.Result(); r.PiBak || r.Points != 4 {
		t.Errorf("result %+v, want 4 points and no 피박", r)
	}
}

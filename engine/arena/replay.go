package arena

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// tape plays back recorded answers in order, one per decision, ignoring the
// game. Illegal answers are played back too, so the referee rejects them again.
type tape struct {
	ds   []Decision
	next *int // shared by both seats: decisions alternate between them
}

func (t tape) Name() string { return "tape" }
func (t tape) Choose(game.View, []game.Move) game.Move {
	if *t.next >= len(t.ds) {
		return game.Move{} // more moves than were recorded: the check below fails
	}
	m := t.ds[*t.next].Chosen
	*t.next++
	return m
}

// Verify replays a recorded game: same seed, same rules, the same answers in
// the same order. The engine must produce exactly the recorded events and
// result. It proves a saved game is what really happened, not edited later.
func Verify(rules game.Rules, rec Record) error {
	n := 0
	p := tape{rec.Decisions, &n}
	got := Match(rec.Seed, rules, [2]Player{p, p})
	switch {
	case n != len(rec.Decisions):
		return fmt.Errorf("replay used %d of %d recorded decisions", n, len(rec.Decisions))
	case !sameJSON(got.Events, rec.Events):
		return fmt.Errorf("replay events differ from the recorded ones")
	case got.Result != rec.Result:
		return fmt.Errorf("replay result %+v, recorded %+v", got.Result, rec.Result)
	case got.Illegal != rec.Illegal:
		return fmt.Errorf("replay illegal moves %v, recorded %v", got.Illegal, rec.Illegal)
	}
	return nil
}

// sameJSON compares two values by their JSON form, so an empty list and a
// missing one (as loaded back from a database) count as the same.
func sameJSON(a, b any) bool {
	ja, err1 := json.Marshal(a)
	jb, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(ja, jb)
}

// Frame is the whole board at one moment of a replay, for viewers. It shows
// both hands: a replay is watched after the game, so nothing is hidden.
type Frame struct {
	EventSeq  int         `json:"eventSeq"`       // events that have happened so far
	Turn      int         `json:"turn" ts:"Seat"` // whose decision is next (0 or 1)
	Hands     [2][]string `json:"hands"`
	Table     []string    `json:"table"`
	Piles     [2][]string `json:"piles"`
	DrawCount int         `json:"drawCount"`
	Scores    [2]int      `json:"scores"`
	Gos       [2]int      `json:"gos"`
	Flipped   string      `json:"flipped,omitempty"` // a flipped card waiting for its player to pick a match
}

// Frames replays a verified game and returns the board before the first
// move and after every decision.
func Frames(rules game.Rules, rec Record) ([]Frame, error) {
	if err := Verify(rules, rec); err != nil {
		return nil, err
	}
	g := game.New(rec.Seed, rules)
	frames := []Frame{frameOf(g)}
	for _, d := range rec.Decisions {
		if err := g.Apply(d.Chosen); err != nil {
			_ = g.Apply(d.Options[0]) // the referee's replacement, as in Match
		}
		frames = append(frames, frameOf(g))
	}
	return frames, nil
}

func frameOf(g *game.Game) Frame {
	v0, v1 := g.ViewFor(0), g.ViewFor(1)
	flipped := ""
	if v0.Flipped != nil {
		flipped = v0.Flipped.ID
	}
	return Frame{
		Flipped:  flipped,
		EventSeq: g.EventCount(), Turn: g.Turn(),
		Hands:     [2][]string{ids(v0.Hand), ids(v1.Hand)},
		Table:     ids(v0.Table),
		Piles:     [2][]string{ids(v0.MyPile), ids(v1.MyPile)},
		DrawCount: v0.DrawCount,
		Scores:    [2]int{v0.MyScore, v1.MyScore},
		Gos:       [2]int{v0.MyGos, v1.MyGos},
	}
}

func ids(cards []hwatu.Card) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.ID
	}
	return out
}

package arena

import (
	"bytes"
	"encoding/json"
	"fmt"

	"hwatu-ai/game"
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

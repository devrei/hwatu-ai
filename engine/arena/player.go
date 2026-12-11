// Package arena runs players against each other and keeps score.
package arena

import (
	"math/rand/v2"

	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// Player is anything that can choose a move: a simple bot or an AI agent.
// This is a Go interface: any type with these two methods counts as a Player.
// AI agents may return a move that is not legal; the arena catches that.
type Player interface {
	Name() string
	Choose(view game.View, legal []game.Move) game.Move
}

// Random picks any legal move. It is the baseline every player should beat:
// if an AI agent cannot beat random, it has learned nothing about the game.
type Random struct{ rng *rand.Rand }

// NewRandom is a "constructor": Go has no classes or `new Random()`, so a
// plain function that builds and returns the value is the convention.
// &Random{...} creates the value and returns a pointer to it.
func NewRandom(seed uint64) *Random { return &Random{rand.New(rand.NewPCG(seed, 2))} }

// Name and Choose below make *Random a Player: no "implements" needed.
func (r *Random) Name() string { return "random" }

func (r *Random) Choose(_ game.View, legal []game.Move) game.Move {
	return legal[r.rng.IntN(len(legal))]
}

// Greedy takes the most valuable cards it can see right now and always stops
// as soon as it may. It uses only its own view, never hidden cards.
// It never plans ahead, yet beats random about 83% of the time: a good
// "is the AI actually smart?" yardstick.
type Greedy struct{} // an empty struct: Greedy needs no data, only methods

func (Greedy) Name() string { return "greedy" }

func (Greedy) Choose(v game.View, legal []game.Move) game.Move {
	best, bestValue := legal[0], -1000.0
	for _, m := range legal {
		if value := greedyValue(v, m); value > bestValue {
			best, bestValue = m, value
		}
	}
	return best
}

// greedyValue scores one move: higher is better. It counts the worth of the
// cards the move captures right away (the flip is unknown, so it is ignored).
func greedyValue(v game.View, m game.Move) float64 {
	switch m.Action {
	case game.Stop:
		return 100
	case game.Go:
		return 0
	case game.Take:
		c, _ := hwatu.CardByID(m.Target)
		return worth(c)
	}
	card, _ := hwatu.CardByID(m.Card)
	var matches []hwatu.Card
	for _, t := range v.Table {
		if t.Month == card.Month {
			matches = append(matches, t)
		}
	}
	switch len(matches) {
	case 0: // nothing to capture: throw away the least valuable card
		return -worth(card)
	case 2:
		target, _ := hwatu.CardByID(m.Target)
		return worth(card) + worth(target)
	}
	total := worth(card)
	for _, t := range matches {
		total += worth(t)
	}
	return total
}

// worth is a rough card value for simple strategies: brights are rarest
// (only 5) and score most, junk is common and scores least.
func worth(c hwatu.Card) float64 {
	switch {
	case c.Kind == hwatu.Bright:
		return 5
	case c.Bird:
		return 4
	case c.Kind == hwatu.Animal || c.Kind == hwatu.Ribbon:
		return 3
	case c.Kind == hwatu.DoubleJunk:
		return 2
	}
	return 1
}

package game

import "github.com/devrei/hwatu-ai/engine/hwatu"

// View is everything one player may know. It never includes the opponent's
// hand or the draw pile order, so no bot or AI agent can see hidden cards.
// In a real game you see your hand, the table and both captured piles, and
// you can count the cards in the opponent's hand, but not see them.
type View struct {
	Phase          Phase        `json:"phase"`
	Hand           []hwatu.Card `json:"hand"`
	Table          []hwatu.Card `json:"table"`
	MyPile         []hwatu.Card `json:"myPile"`
	TheirPile      []hwatu.Card `json:"theirPile"`
	TheirHandCount int          `json:"theirHandCount"`
	DrawCount      int          `json:"drawCount"`
	MyScore        int          `json:"myScore"`
	TheirScore     int          `json:"theirScore"`
	MyGos          int          `json:"myGos"`
	TheirGos       int          `json:"theirGos"`
	Flipped        *hwatu.Card  `json:"flipped,omitempty"` // set while choosing after a flip
	StopAt         int          `json:"stopAt"`            // the score that lets a player stop: 7 in Matgo
}

// ViewFor returns what the given player can see right now.
func (g *Game) ViewFor(player int) View {
	other := 1 - player
	v := View{
		Phase:          g.phase,
		Hand:           clone(g.hands[player]),
		Table:          clone(g.table),
		MyPile:         clone(g.piles[player]),
		TheirPile:      clone(g.piles[other]),
		TheirHandCount: len(g.hands[other]),
		DrawCount:      len(g.draw),
		MyScore:        g.Score(player),
		TheirScore:     g.Score(other),
		MyGos:          g.gos[player],
		TheirGos:       g.gos[other],
		StopAt:         g.rules.StopAt,
	}
	if g.phase == FlipChoice {
		f := g.flipped
		v.Flipped = &f // &f is a pointer to f; a nil pointer means "no flipped card"
	}
	return v
}

// clone copies a slice. Slices share memory with the original, so handing out
// the real slice would let a player change the game's cards.
func clone(cards []hwatu.Card) []hwatu.Card {
	return append([]hwatu.Card{}, cards...)
}

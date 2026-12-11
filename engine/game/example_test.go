package game_test

import (
	"fmt"

	"github.com/devrei/hwatu-ai/engine/game"
)

// Play a whole game with two players who always take the first legal move.
// The same seed always deals the same cards, so games can be replayed.
func Example() {
	g := game.New(1, game.DefaultRules())
	for g.Phase() != game.Over {
		if err := g.Apply(g.LegalMoves()[0]); err != nil {
			panic(err)
		}
	}
	r := g.Result()
	fmt.Printf("winner %d, %d points\n", r.Winner, r.Points)
	// Output:
	// winner 0, 10 points
}

// A player only ever sees what they could see at a real table: never the
// opponent's hand or the order of the draw pile.
func ExampleGame_ViewFor() {
	g := game.New(1, game.DefaultRules())
	v := g.ViewFor(0)
	fmt.Println(len(v.Hand), "cards in hand,", len(v.Table), "on the table,", v.TheirHandCount, "in the opponent's hand")
	// Output:
	// 10 cards in hand, 8 on the table, 10 in the opponent's hand
}

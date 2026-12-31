package hwatu_test

import (
	"fmt"

	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// Score a captured pile with Go-Stop rules.
func ExampleScorePile() {
	var pile []hwatu.Card
	for _, id := range []string{"01-bright", "03-bright", "08-bright"} {
		c, _ := hwatu.CardByID(id)
		pile = append(pile, c)
	}
	s := hwatu.ScorePile(pile)
	fmt.Println("brights:", s.Brights, "total:", s.Total())
	// Output:
	// brights: 3 total: 3
}

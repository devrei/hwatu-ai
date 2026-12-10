package hwatu

// Score breaks a captured pile's Go-Stop points into categories.
// It covers the points a pile earns on its own; multipliers that depend on
// the opponent or on "go" calls (pi-bak, gwang-bak, go counts) come later.
type Score struct {
	Brights, Animals, Ribbons, Junk int
	Godori, RedPoem, Blue, Grass    int
	SwingAsJunk                     bool // September's animal was counted as double junk
}

// Total adds every category.
func (s Score) Total() int {
	return s.Brights + s.Animals + s.Ribbons + s.Junk + s.Godori + s.RedPoem + s.Blue + s.Grass
}

// ScorePile scores captured cards. Only captured cards score in Go-Stop;
// cards in hand or on the table are worth nothing. The player may count September's animal
// as an animal or as double junk, so both choices are tried and the better
// one is returned.
func ScorePile(cards []Card) Score {
	asAnimal := ScoreAs(cards, false)
	asJunk := ScoreAs(cards, true)
	if asJunk.Total() > asAnimal.Total() {
		return asJunk
	}
	return asAnimal
}

// ScoreAs scores the pile with September's animal read one way: as double
// junk when swingAsJunk is true, otherwise as an animal. The payment at the
// end of a game tries both, because a penalty can make the lower score pay more.
// It counts each type of card, then turns the counts into points using the
// table in docs/HOW-TO-PLAY.md.
func ScoreAs(cards []Card, swingAsJunk bool) Score {
	var brights, animals, ribbons, junk int // all start at 0 (Go's "zero value")
	var rain bool                           // starts false
	birds := 0
	sets := map[RibbonSet]int{} // how many ribbons of each set we hold
	usedSwing := false

	// "for _, c := range cards" loops over the cards; _ ignores the index.
	for _, c := range cards {
		switch {
		case c.Swing && swingAsJunk:
			junk += 2
			usedSwing = true
		case c.Kind == Bright:
			brights++
			rain = rain || c.Rain
		case c.Kind == Animal:
			animals++
			if c.Bird {
				birds++
			}
		case c.Kind == Ribbon:
			ribbons++
			sets[c.Set]++
		default:
			junk += c.Points()
		}
	}

	s := Score{SwingAsJunk: usedSwing}
	// A switch with no value runs the first case that is true, top to bottom.
	switch {
	case brights == 5:
		s.Brights = 15
	case brights == 4:
		s.Brights = 4
	case brights == 3 && rain:
		s.Brights = 2
	case brights == 3:
		s.Brights = 3
	}
	s.Animals = over(animals, 5)
	s.Ribbons = over(ribbons, 5)
	s.Junk = over(junk, 10)
	if birds == 3 {
		s.Godori = 5
	}
	// Each ribbon set has exactly three cards.
	if sets[RedPoem] == 3 {
		s.RedPoem = 3
	}
	if sets[Blue] == 3 {
		s.Blue = 3
	}
	if sets[Grass] == 3 {
		s.Grass = 3
	}
	return s
}

// over gives 1 point on reaching the threshold and 1 more for each card past it.
func over(count, threshold int) int {
	if count < threshold {
		return 0
	}
	return count - threshold + 1
}

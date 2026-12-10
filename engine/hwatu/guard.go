package hwatu

import "fmt"

// Detection is what a vision model claims it saw: a month and a kind.
// The struct tags tell encoding/json which JSON keys to use.
type Detection struct {
	Month int    `json:"month"`
	Kind  string `json:"kind"`
}

// Problem explains why one detection was rejected.
type Problem struct {
	Index  int // position in the model's answer
	Reason string
}

// Check treats a model's answer as untrusted. It accepts each detection only
// if that card exists and the same deck still has one left, and returns the
// matching cards plus a reason for every detection it rejected.
//
// This is for the vision part of the project: a camera model looks at a photo
// and lists the cards it thinks it sees. Models make things up, so nothing
// they say is trusted until it passes these checks.
func Check(detections []Detection) ([]Card, []Problem) {
	// A map from month+kind to the cards not yet claimed. Each time a
	// detection matches, one card is used up, so a model cannot claim the
	// January bright twice: there is only one in the deck.
	type key struct { // a struct type declared inside the function, used as the map key
		month int
		kind  Kind
	}
	left := map[key][]Card{}
	for _, c := range deck {
		k := key{c.Month, c.Kind}
		left[k] = append(left[k], c)
	}

	var cards []Card
	var problems []Problem
	for i, d := range detections {
		if d.Month < 1 || d.Month > 12 {
			problems = append(problems, Problem{i, fmt.Sprintf("month %d is not 1-12", d.Month)})
			continue
		}
		kind, ok := ParseKind(d.Kind)
		if !ok {
			problems = append(problems, Problem{i, fmt.Sprintf("kind %q is not a card type", d.Kind)})
			continue
		}
		k := key{d.Month, kind}
		// Reading a map gives the value plus whether the key exists ("comma ok").
		available, exists := left[k]
		switch {
		case !exists:
			problems = append(problems, Problem{i, fmt.Sprintf("month %d has no %s card", d.Month, kind)})
		case len(available) == 0:
			problems = append(problems, Problem{i, fmt.Sprintf("too many month %d %s cards for one deck", d.Month, kind)})
		default:
			cards = append(cards, available[0])
			left[k] = available[1:]
		}
	}
	return cards, problems
}

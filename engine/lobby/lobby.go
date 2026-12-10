// Package lobby lets agents choose their role before a match: play, watch or
// commentate. Like the game referee, the lobby never trusts an answer: it
// checks every choice against the seats that are really open.
package lobby

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Role is what an agent does during a match.
type Role string

const (
	Player      Role = "player"      // one of two seats at the table
	Commentator Role = "commentator" // describes the match in English and Korean
	Spectator   Role = "spectator"   // watches and predicts the winner
)

// Seats is how many agents each role can take; -1 means no limit.
var Seats = map[Role]int{Player: 2, Commentator: 1, Spectator: -1}

// Taken is a choice already made, shown to the agents who decide later.
type Taken struct {
	Name string `json:"name"`
	Role Role   `json:"role"`
}

// Invitation is what an agent is told before it chooses.
type Invitation struct {
	Record string       `json:"record"` // e.g. "12 games: 7 wins, 5 losses"
	Open   map[Role]int `json:"open"`   // seats still free; -1 means unlimited
	Taken  []Taken      `json:"taken"`
}

// Chooser is anything that can pick a role. AI agents implement it; it
// returns the role it asked for and its reason, both untrusted.
type Chooser interface {
	Name() string
	ChooseRole(inv Invitation, problem string) (role, reason string, err error)
}

// Choice records what one agent asked for and what it was given.
type Choice struct {
	Name     string `json:"name"`
	Asked    string `json:"asked"`  // raw answer, may be invalid
	Given    Role   `json:"given"`  // the role the lobby assigned
	Reason   string `json:"reason"` // the agent's own words
	Attempts int    `json:"attempts"`
	Drafted  bool   `json:"drafted"`         // moved by the lobby to fill an empty player seat
	Tries    []Try  `json:"tries,omitempty"` // every answer in order, rejected ones included
}

// Try is one answer to the invitation and, if the lobby refused it, why.
type Try struct {
	Asked   string `json:"asked"`
	Reason  string `json:"reason"`
	Problem string `json:"problem,omitempty"`
}

// Result is the lobby's outcome.
type Result struct {
	Players     [2]string `json:"players"`
	Commentator string    `json:"commentator"` // "" if nobody took the seat
	Spectators  []string  `json:"spectators"`
	Choices     []Choice  `json:"choices"`
}

// Run asks every agent in a shuffled order (so nobody always chooses first)
// and returns who does what. Each agent gets two tries to choose a valid,
// open role; otherwise it becomes a spectator. If fewer than two chose to
// play, spectators are drafted into the empty seats.
func Run(choosers []Chooser, records map[string]string, seed uint64) (Result, error) {
	if len(choosers) < 2 {
		return Result{}, fmt.Errorf("need at least 2 agents, got %d", len(choosers))
	}
	order := slices.Clone(choosers)
	rng := rand.New(rand.NewPCG(seed, 3))
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	open := map[Role]int{}
	for r, n := range Seats {
		open[r] = n
	}
	var taken []Taken
	var choices []Choice

	for _, c := range order {
		choice := Choice{Name: c.Name(), Given: Spectator}
		problem := ""
		for attempt := 1; attempt <= 2; attempt++ {
			choice.Attempts = attempt
			inv := Invitation{Record: records[c.Name()], Open: copyMap(open), Taken: slices.Clone(taken)}
			asked, reason, err := c.ChooseRole(inv, problem)
			if err != nil {
				problem = "your answer could not be read"
				choice.Tries = append(choice.Tries, Try{Problem: problem})
				continue
			}
			choice.Asked, choice.Reason = asked, reason
			role := Role(asked)
			left, known := open[role]
			switch {
			case !known:
				problem = fmt.Sprintf("%q is not a role; choose player, commentator or spectator", asked)
				choice.Tries = append(choice.Tries, Try{asked, reason, problem})
				continue
			case left == 0:
				problem = fmt.Sprintf("there is no free %s seat left", role)
				choice.Tries = append(choice.Tries, Try{asked, reason, problem})
				continue
			}
			choice.Tries = append(choice.Tries, Try{Asked: asked, Reason: reason})
			choice.Given = role
			problem = ""
			break // leaves the attempt loop: the choice is valid
		}
		if open[choice.Given] > 0 {
			open[choice.Given]--
		}
		taken = append(taken, Taken{choice.Name, choice.Given})
		choices = append(choices, choice)
	}

	// Fill empty player seats from the spectators, in the order they chose.
	for i := range choices {
		if open[Player] == 0 {
			break
		}
		if choices[i].Given == Spectator {
			choices[i].Given, choices[i].Drafted = Player, true
			open[Player]--
		}
	}
	if open[Player] > 0 {
		return Result{}, fmt.Errorf("could not fill both player seats")
	}

	var r Result
	n := 0
	for _, ch := range choices {
		switch ch.Given {
		case Player:
			r.Players[n] = ch.Name
			n++
		case Commentator:
			r.Commentator = ch.Name
		case Spectator:
			r.Spectators = append(r.Spectators, ch.Name)
		}
	}
	r.Choices = choices
	return r, nil
}

func copyMap(m map[Role]int) map[Role]int {
	out := make(map[Role]int, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

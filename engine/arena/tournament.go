package arena

import (
	"encoding/json"
	"slices"

	"github.com/devrei/hwatu-ai/engine/game"
)

// Stats is one player's tournament record.
type Stats struct {
	Name       string `json:"name"`
	Games      int    `json:"games"`
	Wins       int    `json:"wins"`
	Losses     int    `json:"losses"`
	Nagari     int    `json:"nagari"`
	PointsWon  int    `json:"pointsWon"`
	PointsLost int    `json:"pointsLost"`
	Illegal    int    `json:"illegal"` // moves the referee rejected
}

// Net is points won minus points lost: the fairest single ranking number.
func (s Stats) Net() int { return s.PointsWon - s.PointsLost }

// Record is everything worth keeping about one finished game.
type Record struct {
	Seed      uint64
	Seats     [2]string // player names; seat 0 moved first
	Result    game.Result
	Illegal   [2]int
	Events    []game.Event
	Decisions []Decision // every move, in order, with the AI's own words when there are any
}

// Decision is one move a player chose, as the arena saw it.
type Decision struct {
	Seat     int          `json:"seat" ts:"Seat"`
	EventSeq int          `json:"eventSeq"` // index of the first event this move caused
	Options  []game.Move  `json:"options"`  // the legal moves offered
	Chosen   game.Move    `json:"chosen"`   // what the player answered, legal or not
	Legal    bool         `json:"legal"`    // false: the referee played Options[0] instead
	Why      *Explanation `json:"why,omitempty"`
}

// Explanation is what an AI player says about its own decision. Bots have none.
type Explanation struct {
	Model    string    `json:"model"`
	Reason   string    `json:"reason"`
	Attempts []Attempt `json:"attempts"` // every reply, including invalid ones; empty when there was only one option
}

// Attempt is one raw reply from the model.
type Attempt struct {
	Reply   string    `json:"reply"`             // exactly what the model sent
	Problem string    `json:"problem,omitempty"` // why the referee rejected it, if it did
	Ms      int64     `json:"ms"`                // how long the model took
	Tools   []ToolUse `json:"tools,omitempty"`   // functions the model called in this reply
}

// ToolUse is one function call an agent made while deciding: what it asked
// and what it was told. Saved so a replay shows how the decision was reached.
type ToolUse struct {
	Name   string          `json:"name"`
	Args   json.RawMessage `json:"args" ts:"Record<string, unknown>"` // always an object of arguments
	Result string          `json:"result,omitempty"`                  // the JSON the tool returned
	Error  string          `json:"error,omitempty"`                   // or why the call was refused
}

// Explainer is a Player that can describe its last decision. The arena asks
// right after each move, so AI players can hand over their raw replies.
type Explainer interface {
	Explain() *Explanation
}

// Match plays one game. Seat 0 moves first. Illegal moves are counted and
// replaced by the first legal move, so a misbehaving agent cannot stall a game.
func Match(seed uint64, rules game.Rules, seats [2]Player) Record {
	g := game.New(seed, rules)
	rec := Record{Seed: seed, Seats: [2]string{seats[0].Name(), seats[1].Name()}}
	// The game loop: ask whoever's turn it is for a move until the game ends.
	for g.Phase() != game.Over { // Go's "while" loop is just for + a condition
		p := g.Turn()
		legal := g.LegalMoves()
		// The player only gets its own view and a copy of the legal moves,
		// so it can neither peek at hidden cards nor change the real list.
		m := seats[p].Choose(g.ViewFor(p), slices.Clone(legal))
		d := Decision{Seat: p, EventSeq: g.EventCount(), Options: legal, Chosen: m, Legal: true}
		// A "type assertion": does this player also have an Explain method?
		if ex, ok := seats[p].(Explainer); ok {
			d.Why = ex.Explain()
		}
		// "if err := ...; err != nil" runs Apply and checks its error in one line.
		if err := g.Apply(m); err != nil {
			rec.Illegal[p]++
			d.Legal = false
			_ = g.Apply(legal[0])
		}
		rec.Decisions = append(rec.Decisions, d)
	}
	rec.Result = g.Result()
	rec.Events = g.Events()
	return rec
}

// Tournament plays n games between a and b, swapping who moves first each
// game so neither gets an advantage. Game i uses seed i, so runs repeat exactly.
// If onGame is not nil it receives every finished game, for example to save it;
// returning an error stops the tournament.
//
// onGame is a "callback": a function passed in as a value, like passing an
// arrow function in TypeScript. The arena stays unaware of databases this way.
func Tournament(n int, rules game.Rules, a, b Player, onGame func(Record) error) (Stats, Stats, error) {
	sa, sb := Stats{Name: a.Name()}, Stats{Name: b.Name()}
	for i := range n { // i goes 0, 1, ..., n-1
		// stats holds pointers (*Stats) so updating stats[0] updates sa or sb itself.
		seats := [2]Player{a, b}
		stats := [2]*Stats{&sa, &sb}
		if i%2 == 1 {
			seats[0], seats[1] = b, a
			stats[0], stats[1] = &sb, &sa
		}
		rec := Match(uint64(i), rules, seats)
		for seat, s := range stats {
			s.Games++
			s.Illegal += rec.Illegal[seat]
			switch rec.Result.Winner {
			case -1:
				s.Nagari++
			case seat:
				s.Wins++
				s.PointsWon += rec.Result.Points
			default:
				s.Losses++
				s.PointsLost += rec.Result.Points
			}
		}
		if onGame != nil {
			if err := onGame(rec); err != nil {
				return sa, sb, err
			}
		}
	}
	return sa, sb, nil
}

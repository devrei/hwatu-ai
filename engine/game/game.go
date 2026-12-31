package game

import (
	"errors"
	"math/rand/v2"
	"slices"

	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// Phase says what kind of decision the game is waiting for.
// The game is a "state machine": it is always in exactly one phase, and each
// move moves it to the next one (Play → maybe FlipChoice → maybe GoStop → next player).
type Phase int

const (
	PlayPhase  Phase = iota + 1 // the player chooses a card from their hand
	FlipChoice                  // the flipped card matches two table cards: choose one
	GoStop                      // the player reached StopAt: go on or stop
	Over
)

// Action is the kind of move.
type Action string

const (
	Play Action = "play" // play Card from hand; Target picks between two matches
	Take Action = "take" // take Target after a flip matched two table cards
	Go   Action = "go"
	Stop Action = "stop"
)

// Move is one decision. It is a plain comparable struct, so a proposed move
// can be checked with slices.Contains against the legal moves.
//
// The text in backticks after each field is a "struct tag": it names the JSON
// key, and omitempty leaves the key out when the field is empty.
type Move struct {
	Action Action `json:"action"`
	Card   string `json:"card,omitempty"`
	Target string `json:"target,omitempty"`
}

// EventKind names a moment worth reporting.
type EventKind string

const (
	EvPlay       EventKind = "play"        // a card is played from hand
	EvFlip       EventKind = "flip"        // the top draw-pile card is turned over
	EvCapture    EventKind = "capture"     // cards move to the player's pile
	EvJjok       EventKind = "jjok"        // 쪽: the flip matches the card just played on an empty month
	EvPpeok      EventKind = "ppeok"       // 뻑: the flip lands on the pair just made; all three stay
	EvTtadak     EventKind = "ttadak"      // 따닥: play and flip both match a pair on the table
	EvPpeokTaken EventKind = "ppeok_taken" // someone captures a 뻑 stack
	EvSseul      EventKind = "sseul"       // 쓸: the table is swept clean
	EvSteal      EventKind = "steal"       // a junk card is taken from the opponent
	EvGo         EventKind = "go"
	EvStop       EventKind = "stop"
	EvNagari     EventKind = "nagari" // 나가리: cards ran out, nobody wins
)

// Event is one entry in the game log.
type Event struct {
	Turn   int       `json:"turn"`
	Player int       `json:"player" ts:"Seat"`
	Kind   EventKind `json:"kind"`
	Cards  []string  `json:"cards,omitempty"`
	Score  int       `json:"score,omitempty"`
}

// Result describes how the game ended.
type Result struct {
	Winner   int  `json:"winner" ts:"Seat | -1"` // -1 for nagari
	Points   int  `json:"points"`                // what the loser pays
	Base     int  `json:"base"`                  // pile score before go bonuses and multipliers
	Gos      int  `json:"gos"`
	PiBak    bool `json:"piBak"`
	GwangBak bool `json:"gwangBak"`
	GoBak    bool `json:"goBak"`
}

// ErrIllegal is returned for any move the game did not offer.
var ErrIllegal = errors.New("illegal move")

// Game is the whole state. Fields are lowercase (private), so other packages
// can only change it through Apply.
//
// [2]X is a fixed-size array of two X, one per player: hands[0] is player 0's hand.
// []X (no number) is a slice, a list that can grow and shrink.
type Game struct {
	rules    Rules
	hands    [2][]hwatu.Card // cards each player holds
	piles    [2][]hwatu.Card // cards each player has captured; points come from here
	table    []hwatu.Card    // face-up cards in the middle
	draw     []hwatu.Card    // face-down draw pile; draw[0] is the top
	turn     int             // whose decision it is: 0 or 1
	turnNo   int             // counts turns, for the event log
	phase    Phase
	gos      [2]int       // how many times each player called go
	calledAt [2]int       // score at each player's last go call
	ppeok    map[int]bool // months stuck together by a 뻑, waiting for the 4th card
	steals   int          // junk steals earned this turn, paid in finishTurn
	flipped  hwatu.Card   // the flipped card while waiting for a FlipChoice
	result   Result
	events   []Event
}

// New shuffles with the given seed and deals: 10 cards each, 8 on the table,
// 20 in the draw pile. The same seed always gives the same game, which makes
// tournaments repeatable: game 17 can be replayed exactly, any time.
//
// It returns *Game, a pointer: callers share this one game instead of copies.
func New(seed uint64, rules Rules) *Game {
	// A seeded random number generator (the second number is just a fixed constant).
	rng := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15))
	for { // "for" with no condition loops until a return
		cards := hwatu.Deck()
		// Shuffle takes a function that swaps two positions; a, b = b, a swaps in Go.
		rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
		// cards[0:10:10] is cards 0-9; the third number caps its capacity so
		// appending to one hand can never overwrite the other hand's cards.
		g := &Game{
			rules: rules,
			hands: [2][]hwatu.Card{cards[0:10:10], cards[10:20:20]},
			table: slices.Clone(cards[20:28]),
			draw:  slices.Clone(cards[28:]),
			phase: PlayPhase,
			ppeok: map[int]bool{},
		}
		// Four cards of one month on the table cannot be played fairly: redeal.
		if !fourOfAMonth(g.table) {
			g.hands[0] = slices.Clone(g.hands[0])
			g.hands[1] = slices.Clone(g.hands[1])
			return g
		}
	}
}

func fourOfAMonth(cards []hwatu.Card) bool {
	count := map[int]int{}
	for _, c := range cards {
		count[c.Month]++
		if count[c.Month] == 4 {
			return true
		}
	}
	return false
}

// Turn returns whose decision it is.
func (g *Game) Turn() int { return g.turn }

// Phase returns what the game is waiting for.
func (g *Game) Phase() Phase { return g.phase }

// Result is meaningful once Phase is Over.
func (g *Game) Result() Result { return g.result }

// Events returns a copy of the log so far.
func (g *Game) Events() []Event { return slices.Clone(g.events) }

// EventCount is how many events have happened so far, without copying them.
func (g *Game) EventCount() int { return len(g.events) }

// Score returns a player's current pile score.
func (g *Game) Score(player int) int { return hwatu.ScorePile(g.piles[player]).Total() }

// matches returns the table cards of a month: the cards a card of that month
// would capture. Matching months is the heart of the game.
func (g *Game) matches(month int) []hwatu.Card {
	var out []hwatu.Card
	for _, c := range g.table {
		if c.Month == month {
			out = append(out, c)
		}
	}
	return out
}

// LegalMoves lists every move the current player may make. Players never
// invent moves; they pick from this list. That keeps every rule in one place.
func (g *Game) LegalMoves() []Move {
	var moves []Move // a nil slice; append works on it fine
	switch g.phase {
	case PlayPhase:
		// Any card in hand may be played. When two table cards share its
		// month, the player must also say which one to capture, so that
		// card becomes two separate moves.
		for _, c := range g.hands[g.turn] {
			m := g.matches(c.Month)
			if len(m) == 2 {
				for _, t := range m {
					moves = append(moves, Move{Action: Play, Card: c.ID, Target: t.ID})
				}
			} else {
				moves = append(moves, Move{Action: Play, Card: c.ID})
			}
		}
	case FlipChoice:
		for _, t := range g.matches(g.flipped.Month) {
			moves = append(moves, Move{Action: Take, Target: t.ID})
		}
	case GoStop:
		// Stopping is always allowed. Going on only makes sense if cards remain.
		moves = append(moves, Move{Action: Stop})
		if len(g.hands[0])+len(g.hands[1]) > 0 {
			moves = append(moves, Move{Action: Go})
		}
	}
	return moves
}

// Apply makes a move. Anything not in LegalMoves is rejected unchanged,
// which is how untrusted players (including AI agents) are kept honest.
func (g *Game) Apply(m Move) error {
	if !slices.Contains(g.LegalMoves(), m) {
		return ErrIllegal
	}
	switch m.Action {
	case Play:
		g.play(m)
	case Take:
		// The flipped card matched two table cards and the player picked one.
		g.capture(g.flipped, g.remove(m.Target))
		g.finishTurn()
	case Go:
		// Remember the score at this call: the player may only call go or
		// stop again after scoring more than this.
		g.gos[g.turn]++
		g.calledAt[g.turn] = g.Score(g.turn)
		g.log(EvGo, nil, g.calledAt[g.turn])
		g.nextTurn()
	case Stop:
		g.log(EvStop, nil, g.Score(g.turn))
		g.end(g.turn)
	}
	return nil
}

// play runs one turn: play a card from hand, then flip the top of the draw
// pile. See docs/HOW-TO-PLAY.md for the rules in plain words.
func (g *Game) play(m Move) {
	g.turnNo++
	// "card, _ :=" ignores the second result (found or not): Apply already
	// checked that the move is legal, so the card exists.
	card, _ := hwatu.CardByID(m.Card)
	// Take the card out of the hand. DeleteFunc removes items for which the
	// small inline function (a closure, like an arrow function) returns true.
	g.hands[g.turn] = slices.DeleteFunc(g.hands[g.turn], func(c hwatu.Card) bool { return c.ID == card.ID })
	g.log(EvPlay, []string{card.ID}, 0)
	onTable := g.matches(card.Month) // what the played card could capture

	// Flip the top card of the draw pile.
	flip := g.draw[0]
	g.draw = g.draw[1:]
	g.log(EvFlip, []string{flip.ID}, 0)

	// Special case: the flipped card is the same month as the played card.
	// What happens depends on how many cards of that month were on the table.
	if flip.Month == card.Month {
		switch len(onTable) {
		case 0: // 쪽 jjok: nothing to match, but the flip matched my own card.
			g.log(EvJjok, nil, 0)
			g.capture(card, flip)
			g.steals++ // reward: take one junk from the opponent (done in finishTurn)
		case 1: // 뻑 ppeok: three of a month now; nobody captures, they stay stuck together.
			g.log(EvPpeok, nil, 0)
			g.table = append(g.table, card, flip)
			g.ppeok[card.Month] = true // whoever plays the 4th card later gets a bonus
		case 2: // 따닥 ttadak: two on the table plus my two = all four of the month.
			g.log(EvTtadak, nil, 0)
			g.capture(card, flip, g.remove(onTable[0].ID), g.remove(onTable[1].ID))
			g.steals++
		}
		g.finishTurn()
		return
	}

	// Usual case: the played card and the flipped card are different months,
	// so each one captures (or stays on the table) on its own.
	g.settle(card, onTable, m.Target)
	onTable = g.matches(flip.Month)
	if len(onTable) == 2 {
		// The flip matches two table cards: the player must choose. Pause the
		// turn here; Apply resumes it when the player sends a Take move.
		g.flipped = flip
		g.phase = FlipChoice
		return
	}
	g.settle(flip, onTable, "")
	g.finishTurn()
}

// settle places a card on the table or captures with it, depending on how
// many table cards share its month.
func (g *Game) settle(card hwatu.Card, onTable []hwatu.Card, target string) {
	switch len(onTable) {
	case 0: // no match: the card stays on the table
		g.table = append(g.table, card)
	case 1: // one match: capture the pair
		g.capture(card, g.remove(onTable[0].ID))
	case 2: // two matches: capture the one the player chose (target)
		g.capture(card, g.remove(target))
	case 3: // three matches: capture all four cards of the month
		// taken... below "spreads" the slice into separate arguments, like ...taken in TS.
		taken := []hwatu.Card{card}
		for _, c := range onTable {
			taken = append(taken, g.remove(c.ID))
		}
		if g.ppeok[card.Month] {
			delete(g.ppeok, card.Month)
			g.log(EvPpeokTaken, nil, 0)
			g.steals++
		}
		g.capture(taken...)
	}
}

func (g *Game) remove(id string) hwatu.Card {
	i := slices.IndexFunc(g.table, func(c hwatu.Card) bool { return c.ID == id })
	c := g.table[i]
	g.table = slices.Delete(g.table, i, i+1)
	return c
}

// capture moves cards into the current player's captured pile.
// "cards ...hwatu.Card" accepts any number of cards, like (...cards) in TS.
func (g *Game) capture(cards ...hwatu.Card) {
	ids := make([]string, len(cards)) // make creates a slice of this length, filled with ""
	for i, c := range cards {
		ids[i] = c.ID
	}
	g.piles[g.turn] = append(g.piles[g.turn], cards...)
	g.log(EvCapture, ids, 0)
}

// finishTurn wraps up a turn: sweep bonus, junk steals, then either offer
// go/stop or pass the turn to the other player.
func (g *Game) finishTurn() {
	// 쓸 sseul: the table was swept clean (not counted on the very last turn).
	if len(g.table) == 0 && len(g.draw) > 0 {
		g.log(EvSseul, nil, 0)
		g.steals++
	}
	// Pay out every steal earned this turn (jjok, ttadak, ppeok, sseul).
	for ; g.steals > 0; g.steals-- {
		g.steal()
	}
	// Reaching 7 points (and more than at the last go call) lets the player
	// choose go or stop.
	score := g.Score(g.turn)
	if score >= g.rules.StopAt && score > g.calledAt[g.turn] {
		g.phase = GoStop
		return
	}
	g.nextTurn()
}

// steal takes one junk card from the opponent, single junk first.
func (g *Game) steal() {
	other := 1 - g.turn
	for _, kind := range []hwatu.Kind{hwatu.Junk, hwatu.DoubleJunk} {
		i := slices.IndexFunc(g.piles[other], func(c hwatu.Card) bool { return c.Kind == kind })
		if i >= 0 {
			c := g.piles[other][i]
			g.piles[other] = slices.Delete(g.piles[other], i, i+1)
			g.piles[g.turn] = append(g.piles[g.turn], c)
			g.log(EvSteal, []string{c.ID}, 0)
			return
		}
	}
}

// nextTurn passes play to the other player (1 - 0 = 1, 1 - 1 = 0). If they
// have no cards left, every card has been played and nobody stopped: 나가리.
func (g *Game) nextTurn() {
	g.turn = 1 - g.turn
	g.phase = PlayPhase
	if len(g.hands[g.turn]) == 0 {
		g.log(EvNagari, nil, 0)
		g.result = Result{Winner: -1}
		g.phase = Over
	}
}

// junkValue counts a pile's junk for 피박. September's animal counts as double
// junk here: its owner may read it either way, and reading it as junk can
// only help a losing player escape the penalty.
func junkValue(pile []hwatu.Card) int {
	total := 0
	for _, c := range pile {
		if c.Swing {
			total += 2
			continue
		}
		total += c.Points()
	}
	return total
}

// end finishes the game after a stop and works out what the loser pays.
// The winner's September animal is read whichever way pays more: counting it
// as junk can lower the pile's points by one yet add 피박, which doubles them.
func (g *Game) end(winner int) {
	r := g.payment(winner, false)
	if asJunk := g.payment(winner, true); asJunk.Points > r.Points {
		r = asJunk
	}
	g.result = r
	g.phase = Over
}

// payment is what the loser pays, with the winner's September animal read one way.
func (g *Game) payment(winner int, swingAsJunk bool) Result {
	loser := 1 - winner
	s := hwatu.ScoreAs(g.piles[winner], swingAsJunk)
	r := Result{Winner: winner, Base: s.Total(), Gos: g.gos[winner]}
	points := r.Base
	// Go bonus: +1 and +2 for the first two calls, then doubling.
	// "<<" shifts bits left: x << 1 is x*2, x << 2 is x*4.
	if r.Gos <= 2 {
		points += r.Gos
	} else {
		points = (points + 2) << (r.Gos - 2)
	}
	// Each "bak" (박) penalty doubles the payment. They can stack.
	// 피박: the winner scored with junk and the loser has very little junk.
	if s.Junk > 0 && junkValue(g.piles[loser]) <= g.rules.PiBakMax {
		r.PiBak = true
		points *= 2
	}
	// 광박: the winner scored with brights and the loser has no bright at all.
	if s.Brights > 0 && !slices.ContainsFunc(g.piles[loser], func(c hwatu.Card) bool { return c.Kind == hwatu.Bright }) {
		r.GwangBak = true
		points *= 2
	}
	if g.gos[loser] > 0 { // the loser called go and then lost: 고박
		r.GoBak = true
		points *= 2
	}
	r.Points = points
	return r
}

// log adds an entry to the event log that replays and commentary read.
func (g *Game) log(kind EventKind, cards []string, score int) {
	g.events = append(g.events, Event{Turn: g.turnNo, Player: g.turn, Kind: kind, Cards: cards, Score: score})
}

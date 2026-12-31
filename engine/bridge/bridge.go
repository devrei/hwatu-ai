// Package bridge is the engine as the browser sees it: plain values in and
// out, ready to be turned into JSON. cmd/wasm hands these functions to
// JavaScript; keeping them here, outside the WebAssembly build, lets them be
// tested like any other Go code.
package bridge

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
	"github.com/devrei/hwatu-ai/engine/table"
	"github.com/devrei/hwatu-ai/engine/view"
)

// Card is one card with everything the rules page shows about it.
type Card struct {
	ID        string `json:"id"`
	Month     int    `json:"month"`
	MonthName string `json:"monthName"`
	Kind      string `json:"kind" ts:"CardKind"`
	Set       string `json:"set,omitempty" ts:"RibbonSet"` // red poem, blue or grass, for ribbons
	Bird      bool   `json:"bird,omitempty"`
	Rain      bool   `json:"rain,omitempty"`
	Swing     bool   `json:"swing,omitempty"`
}

var setNames = map[hwatu.RibbonSet]string{hwatu.RedPoem: "red poem", hwatu.Blue: "blue", hwatu.Grass: "grass"}

// kindName is a kind as card ids spell it ("double-junk"), which is how the
// web names kinds too; Kind.String says "double_junk".
func kindName(k hwatu.Kind) string { return strings.ReplaceAll(k.String(), "_", "-") }

// Deck is all 48 cards in deck order: month by month.
func Deck() []Card {
	var out []Card
	for _, c := range hwatu.Deck() {
		out = append(out, Card{ID: c.ID, Month: c.Month, MonthName: view.MonthName(c.Month), Kind: kindName(c.Kind),
			Set: setNames[c.Set], Bird: c.Bird, Rain: c.Rain, Swing: c.Swing})
	}
	return out
}

// Points is a pile's score by category, as the engine counts it.
type Points struct {
	Brights     int  `json:"brights"`
	Animals     int  `json:"animals"`
	Ribbons     int  `json:"ribbons"`
	Junk        int  `json:"junk"`
	Godori      int  `json:"godori"`
	RedPoem     int  `json:"redPoem"`
	Blue        int  `json:"blue"`
	Grass       int  `json:"grass"`
	SwingAsJunk bool `json:"swingAsJunk"`
	Total       int  `json:"total"`
}

// Score counts the points of a pile of card ids. A card named twice or not
// at all is an error, so the page cannot show a score for an impossible pile.
func Score(ids []string) (Points, error) {
	seen := map[string]bool{}
	var pile []hwatu.Card
	for _, id := range ids {
		c, ok := hwatu.CardByID(id)
		if !ok {
			return Points{}, fmt.Errorf("no card %q", id)
		}
		if seen[id] {
			return Points{}, fmt.Errorf("card %q named twice", id)
		}
		seen[id] = true
		pile = append(pile, c)
	}
	s := hwatu.ScorePile(pile)
	return Points{Brights: s.Brights, Animals: s.Animals, Ribbons: s.Ribbons, Junk: s.Junk, Godori: s.Godori,
		RedPoem: s.RedPoem, Blue: s.Blue, Grass: s.Grass, SwingAsJunk: s.SwingAsJunk, Total: s.Total()}, nil
}

// Move is one legal move: its id, the move itself and what it does in words.
type Move struct {
	ID   string    `json:"id"`
	Move game.Move `json:"move"`
	Text string    `json:"text"`
}

// Seen is what the player sees, with cards as ids ("08-animal"), the way
// replay files name them.
type Seen struct {
	Hand           []string `json:"hand"`
	Table          []string `json:"table"`
	MyPile         []string `json:"myPile"`
	TheirPile      []string `json:"theirPile"`
	TheirHandCount int      `json:"theirHandCount"`
	DrawCount      int      `json:"drawCount"`
	MyScore        int      `json:"myScore"`
	TheirScore     int      `json:"theirScore"`
	MyGos          int      `json:"myGos"`
	TheirGos       int      `json:"theirGos"`
	Flipped        string   `json:"flipped,omitempty"` // a flipped card that matched two table cards
}

func ids(cards []hwatu.Card) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.ID
	}
	return out
}

// SeenOf is a player's view with cards as ids.
func SeenOf(v game.View) Seen {
	s := Seen{Hand: ids(v.Hand), Table: ids(v.Table), MyPile: ids(v.MyPile), TheirPile: ids(v.TheirPile),
		TheirHandCount: v.TheirHandCount, DrawCount: v.DrawCount, MyScore: v.MyScore, TheirScore: v.TheirScore,
		MyGos: v.MyGos, TheirGos: v.TheirGos}
	if v.Flipped != nil {
		s.Flipped = v.Flipped.ID
	}
	return s
}

// State is the practice game after a call: what the player sees, what they
// may do, and everything that happened since their last move.
type State struct {
	Seed   uint64       `json:"seed"`
	Seat   int          `json:"seat" ts:"Seat"`
	View   Seen         `json:"view"`
	Moves  []Move       `json:"moves"`
	Events []game.Event `json:"events"` // since the last call, the bot's moves included
	Over   bool         `json:"over"`
	Winner string       `json:"winner,omitempty"` // "you", the bot's name, or "" for nagari
	Result *game.Result `json:"result,omitempty"`
}

// Game is one practice game against the greedy bot.
type Game struct {
	t    *table.Table
	seen int // events already handed to the page
}

// NewGame deals a game. The same seed always deals the same cards. If the
// player moves second, the bot's first turn is in the events.
func NewGame(seed uint64, goFirst bool) (*Game, State) {
	seat := 0
	if !goFirst {
		seat = 1
	}
	g := &Game{t: table.New(seed, game.DefaultRules(), "you", arena.Greedy{}, seat)}
	return g, g.state()
}

// Play makes the move with this id (m1, m2, ...) and lets the bot answer.
func (g *Game) Play(id string) (State, error) {
	_, legal := g.t.Turn()
	i := view.MoveIndex(id, len(legal))
	if i < 0 {
		return State{}, fmt.Errorf("%q is not one of the offered moves", id)
	}
	if _, err := g.t.Play(legal[i], nil); err != nil {
		return State{}, err
	}
	return g.state(), nil
}

// Tool runs one of the players' information tools on the current turn and
// returns its JSON answer.
func (g *Game) Tool(name string, args json.RawMessage) (json.RawMessage, error) {
	v, legal := g.t.Turn()
	out, err := view.RunTool(name, args, v, legal)
	return json.RawMessage(out), err
}

func (g *Game) state() State {
	v, legal := g.t.Turn()
	all := g.t.Events()
	st := State{Seed: g.t.Seed, Seat: g.t.Seat(), View: SeenOf(v), Moves: []Move{},
		Events: append([]game.Event{}, all[g.seen:]...)} // [] rather than null when nothing happened
	g.seen = len(all)
	for i, m := range legal {
		st.Moves = append(st.Moves, Move{ID: view.MoveID(i), Move: m, Text: view.MoveText(v, m)})
	}
	if over, winner, r := g.t.Result(); over {
		st.Over, st.Winner, st.Result = true, winner, &r
	}
	return st
}

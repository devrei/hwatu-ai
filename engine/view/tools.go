package view

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
)

// Tool describes one function a model may call. Parameters is a JSON
// schema, the same shape OpenAI, Anthropic, Ollama and MCP all use.
type Tool struct {
	Type     string       `json:"type"` // always "function"
	Function ToolFunction `json:"function"`
}

// ToolFunction is a tool's name, what it does, and its arguments' schema.
type ToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// The game tools let an agent work things out before it moves, the way a
// human player counts cards in their head. Every tool reads only the
// player's own game.View, so no tool can reveal the opponent's hand or the
// order of the draw pile.
//
// A tool is two halves: a description the model reads (name, purpose, JSON
// schema of the arguments) and a Go function this program runs when the
// model asks. The model never runs code; it only asks.

// PlayMove is the tool that ends a decision. Answering by calling a tool,
// rather than writing JSON text, is the usual pattern for tool-using agents.
const PlayMove = "play_move"

func tool(name, description string, properties map[string]any, required ...string) Tool {
	if required == nil {
		required = []string{}
	}
	return Tool{Type: "function", Function: ToolFunction{
		Name:        name,
		Description: description,
		Parameters:  map[string]any{"type": "object", "properties": properties, "required": required},
	}}
}

// GameTools is what an agent is offered on every decision.
var GameTools = []Tool{
	tool("unseen_cards",
		"Which cards of one month you have not seen yet. Each month has 4 cards; an unseen card is either in the opponent's hand or in the draw pile (you cannot know which).",
		map[string]any{"month": map[string]any{"type": "integer", "minimum": 1, "maximum": 12}},
		"month"),
	tool("score_if",
		"What one of your legal moves captures right away, and your score afterwards. It cannot know the card that will be flipped from the draw pile, so that part is left out.",
		map[string]any{"move": map[string]any{"type": "string", "description": "a move id from the list, e.g. m2"}},
		"move"),
	tool("pile_breakdown",
		"Points by category (brights, animals, ribbons, junk, sets) for your captured pile or your opponent's, and how many more points they need before they could stop (7 in Matgo).",
		map[string]any{"player": map[string]any{"type": "string", "enum": []string{"me", "opponent"}}},
		"player"),
	tool(PlayMove,
		"Make your move. Call this exactly once, when you have decided.",
		map[string]any{
			"move":   map[string]any{"type": "string", "description": "a move id from the list, e.g. m2"},
			"reason": map[string]any{"type": "string", "description": "one short sentence, in character"},
		},
		"move", "reason"),
}

// RunTool runs one of the information tools and returns its result as JSON
// text; the agent loop, the MCP server and the browser all call it. A bad argument is an
// error the model is shown, so it can correct itself, like an illegal move.
func RunTool(name string, args json.RawMessage, v game.View, legal []game.Move) (string, error) {
	var out any
	switch name {
	case "unseen_cards":
		var a struct{ Month int }
		if err := json.Unmarshal(args, &a); err != nil || a.Month < 1 || a.Month > 12 {
			return "", fmt.Errorf("month must be a number from 1 to 12")
		}
		out = UnseenCards(v, a.Month)
	case "score_if":
		var a struct{ Move string }
		if err := json.Unmarshal(args, &a); err != nil {
			return "", fmt.Errorf("move must be a move id such as m1")
		}
		i := MoveIndex(a.Move, len(legal))
		if i < 0 {
			return "", fmt.Errorf("%q is not one of the offered moves", a.Move)
		}
		out = ScoreIf(v, legal[i])
	case "pile_breakdown":
		var a struct{ Player string }
		if err := json.Unmarshal(args, &a); err != nil || (a.Player != "me" && a.Player != "opponent") {
			return "", fmt.Errorf(`player must be "me" or "opponent"`)
		}
		pile := v.MyPile
		if a.Player == "opponent" {
			pile = v.TheirPile
		}
		out = Breakdown(pile, v.StopAt)
	default:
		return "", fmt.Errorf("there is no tool %q", name)
	}
	b, err := json.Marshal(out)
	return string(b), err
}

// MoveIndex turns "m3" into 2, or -1 when it names no offered move.
func MoveIndex(id string, n int) int {
	for i := range n {
		if MoveID(i) == id {
			return i
		}
	}
	return -1
}

// Unseen is where the cards of one month are, as far as a player knows.
type Unseen struct {
	Month  int      `json:"month"`
	Name   string   `json:"name"`
	Seen   []string `json:"seen"`   // where each seen card is
	Unseen []string `json:"unseen"` // in the opponent's hand or the draw pile
}

// UnseenCards answers the unseen_cards tool.
func UnseenCards(v game.View, month int) Unseen {
	where := map[string]string{}
	mark := func(cards []hwatu.Card, place string) {
		for _, c := range cards {
			where[c.ID] = place
		}
	}
	mark(v.Hand, "your hand")
	mark(v.Table, "table")
	mark(v.MyPile, "your pile")
	mark(v.TheirPile, "opponent's pile")
	if v.Flipped != nil {
		mark([]hwatu.Card{*v.Flipped}, "just flipped")
	}
	u := Unseen{Month: month, Name: monthNames[month], Seen: []string{}, Unseen: []string{}}
	for _, c := range hwatu.Deck() {
		if c.Month != month {
			continue
		}
		if place, ok := where[c.ID]; ok {
			u.Seen = append(u.Seen, c.ID+" ("+place+")")
		} else {
			u.Unseen = append(u.Unseen, Describe(c))
		}
	}
	return u
}

// Preview is what a move captures before the flip, and the score after.
type Preview struct {
	Captures   []string `json:"captures"`
	ScoreNow   int      `json:"score_now"`
	ScoreAfter int      `json:"score_after"`
	Note       string   `json:"note"`
}

// ScoreIf previews a move's own capture, by the same rules as game.settle,
// leaving out the flip that follows. Steals and bonuses are left out too.
func ScoreIf(v game.View, m game.Move) Preview {
	p := Preview{Captures: []string{}, ScoreNow: v.MyScore, ScoreAfter: v.MyScore}
	var taken []hwatu.Card
	switch m.Action {
	case game.Go:
		p.Note = "go: nothing is captured; the game goes on"
		return p
	case game.Stop:
		p.Note = fmt.Sprintf("stop: the game ends and you win with %d points", v.MyScore)
		return p
	case game.Take:
		t, _ := hwatu.CardByID(m.Target)
		taken = []hwatu.Card{*v.Flipped, t}
		p.Note = "the flipped card captures the card you choose"
	case game.Play:
		c, _ := hwatu.CardByID(m.Card)
		var matches []hwatu.Card
		for _, t := range v.Table {
			if t.Month == c.Month {
				matches = append(matches, t)
			}
		}
		switch len(matches) {
		case 0:
			p.Note = "no match: the card stays on the table (the flipped card may still match it)"
		case 2:
			t, _ := hwatu.CardByID(m.Target)
			taken = []hwatu.Card{c, t}
		default: // one match, or three: all four cards of the month
			taken = append([]hwatu.Card{c}, matches...)
		}
		if p.Note == "" {
			p.Note = "before the flip: the flipped card may capture more, or match this month and change it"
		}
	}
	for _, c := range taken {
		p.Captures = append(p.Captures, Describe(c))
	}
	p.ScoreAfter = hwatu.ScorePile(append(slices.Clone(v.MyPile), taken...)).Total()
	return p
}

// PileScore is a pile's points by category.
type PileScore struct {
	Cards        int            `json:"cards"`
	Counts       map[string]int `json:"counts"` // cards of each kind
	Points       map[string]int `json:"points"` // only categories that score
	Total        int            `json:"total"`
	NeededToStop int            `json:"needed_to_stop"`
	SwingCounted string         `json:"september_animal,omitempty"`
}

// Breakdown scores a pile by category, and how far it is from stopAt, the
// score that lets a player stop.
func Breakdown(pile []hwatu.Card, stopAt int) PileScore {
	s := hwatu.ScorePile(pile)
	b := PileScore{Cards: len(pile), Counts: map[string]int{}, Points: map[string]int{}, Total: s.Total(),
		NeededToStop: max(0, stopAt-s.Total())}
	for _, c := range pile {
		b.Counts[c.Kind.String()]++
	}
	for name, n := range map[string]int{"brights": s.Brights, "animals": s.Animals, "ribbons": s.Ribbons,
		"junk": s.Junk, "godori": s.Godori, "red poem": s.RedPoem, "blue": s.Blue, "grass": s.Grass} {
		if n > 0 {
			b.Points[name] = n
		}
	}
	if slices.ContainsFunc(pile, func(c hwatu.Card) bool { return c.Swing }) {
		b.SwingCounted = "counted as an animal"
		if s.SwingAsJunk {
			b.SwingCounted = "counted as double junk"
		}
	}
	return b
}

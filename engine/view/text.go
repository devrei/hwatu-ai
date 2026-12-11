// Package view is what one player knows and can ask about: the situation
// as text, the legal moves named m1, m2, ..., and the tools that answer
// questions from the player's own view. Our agents (Ollama function
// calling), the MCP server and the browser build all share it. It needs no
// network, so it stays small when compiled to WebAssembly.
package view

import (
	"fmt"
	"strings"

	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/hwatu"
)

var monthNames = [13]string{"", "pine", "plum", "cherry", "black clover", "orchid", "peony",
	"red clover", "pampas", "chrysanthemum", "maple", "paulownia", "rain"}

// Describe turns a card into words a model, or a person, can reason about.
func Describe(c hwatu.Card) string {
	extra := ""
	switch {
	case c.Bird:
		extra = ", godori bird"
	case c.Rain:
		extra = ", rain bright"
	case c.Swing:
		extra = ", can count as double junk"
	case c.Set == hwatu.RedPoem:
		extra = ", red poem set"
	case c.Set == hwatu.Blue:
		extra = ", blue set"
	case c.Set == hwatu.Grass:
		extra = ", grass set"
	}
	return fmt.Sprintf("%s (month %d %s, %s%s)", c.ID, c.Month, monthNames[c.Month], c.Kind, extra)
}

func list(cards []hwatu.Card) string {
	if len(cards) == 0 {
		return "  (none)\n"
	}
	var b strings.Builder
	for _, c := range cards {
		b.WriteString("  - " + Describe(c) + "\n")
	}
	return b.String()
}

// RulesSummary is sent to the model at the start of every decision.
// Text between backticks is a raw string: line breaks are kept as written.
const RulesSummary = `You are playing Matgo, two-player Go-Stop with Korean hwatu cards.
On your turn you play a card from your hand. If a table card has the same month, you capture both;
then the top card of the draw pile is flipped and captures the same way.
Points from your captured pile: 3 brights = 3 (2 if one is the rain bright), 4 brights = 4, 5 = 15;
5 animals = 1, +1 each extra; all 3 godori birds = 5; 5 ribbons = 1, +1 each extra;
each complete ribbon set (red poem, blue, grass) = 3; 10 junk = 1, +1 each extra (double junk counts 2).
At 7 points you may stop and win, or go for more points; if you go and the opponent then wins, you pay double.`

// MoveID is how a move is named to a player: m1, m2, ...
func MoveID(i int) string { return fmt.Sprintf("m%d", i+1) }

// MonthName is a month's flower, as players name it: 1 is pine.
func MonthName(month int) string { return monthNames[month] }

// MoveText says what a legal move does, in the words the agents see.
func MoveText(v game.View, m game.Move) string { return explain(v, m) }

// explain says what a legal move does, using only information the player can see.
func explain(v game.View, m game.Move) string {
	switch m.Action {
	case game.Go:
		return "GO: keep playing for more points; if the opponent wins later you pay double"
	case game.Stop:
		return fmt.Sprintf("STOP: end the game now and win with %d points", v.MyScore)
	case game.Take:
		t, _ := hwatu.CardByID(m.Target)
		return "take " + Describe(t) + " with the flipped card"
	}
	c, _ := hwatu.CardByID(m.Card)
	var matches []string
	for _, t := range v.Table {
		if t.Month == c.Month && (m.Target == "" || t.ID == m.Target) {
			matches = append(matches, t.ID)
		}
	}
	if len(matches) == 0 {
		return "play " + Describe(c) + "; no match, it stays on the table"
	}
	return "play " + Describe(c) + "; captures " + strings.Join(matches, ", ")
}

// Situation describes what a player can see and lists the legal moves.
// The model never sees the game's Go structs, only this text, so the text
// must hold everything a human player at the table would know.
// strings.Builder collects text efficiently; fmt.Fprintf writes formatted
// text into it (%d is a number, %s a string).
func Situation(v game.View, legal []game.Move) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Your score: %d (gos called: %d). Opponent score: %d (gos called: %d).\n",
		v.MyScore, v.MyGos, v.TheirScore, v.TheirGos)
	fmt.Fprintf(&b, "Opponent has %d cards in hand; %d cards left in the draw pile.\n\n", v.TheirHandCount, v.DrawCount)
	b.WriteString("Your hand:\n" + list(v.Hand))
	b.WriteString("Table:\n" + list(v.Table))
	b.WriteString("Your captured cards:\n" + list(v.MyPile))
	b.WriteString("Opponent's captured cards:\n" + list(v.TheirPile))
	if v.Flipped != nil {
		b.WriteString("\nThe flipped card " + Describe(*v.Flipped) + " matches two table cards. Choose one.\n")
	}
	b.WriteString("\nLegal moves:\n")
	for i, m := range legal {
		fmt.Fprintf(&b, "  %s: %s\n", MoveID(i), explain(v, m))
	}
	return b.String()
}

// EventLine is one game event as a line, told from seat's side: the player
// in seat is "you" and the other is called other.
func EventLine(e game.Event, seat int, other string) string {
	who := other
	if e.Player == seat {
		who = "you"
	}
	line := who + ": " + string(e.Kind)
	if len(e.Cards) > 0 {
		line += " " + strings.Join(e.Cards, ", ")
	}
	if e.Score > 0 {
		line += fmt.Sprintf(" (score %d)", e.Score)
	}
	return line
}

// ResultText says how a finished game ended. winner is "you", the other
// player's name, or "" for nagari.
func ResultText(winner string, r game.Result) string {
	if winner == "" {
		return "Game over: nagari, nobody won."
	}
	return fmt.Sprintf("Game over: %s won %d points (base %d, gos %d, pi-bak %t, gwang-bak %t, go-bak %t).",
		winner, r.Points, r.Base, r.Gos, r.PiBak, r.GwangBak, r.GoBak)
}

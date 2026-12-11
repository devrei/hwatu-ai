// Package spectate asks the spectator agents to predict who will win, before
// the game and again right after each go call, and scores their forecasts.
package spectate

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/commentary"
)

// Moment is a point in the game where spectators are asked.
type Moment struct {
	EventSeq int      `json:"eventSeq"` // 0 is before the first card
	Label    string   `json:"label"`
	Facts    []string `json:"facts"`
}

// Prediction is one spectator's forecast at one moment.
type Prediction struct {
	Spectator  string          `json:"spectator"`
	EventSeq   int             `json:"eventSeq"`
	Winner     string          `json:"winner"`     // "" if no valid answer was given
	Confidence float64         `json:"confidence"` // 0.5 to 1: how sure the winner wins
	Reason     string          `json:"reason"`
	Tries      []arena.Attempt `json:"tries"` // every raw reply
}

// Moments picks when to ask: before the game, and after every go call.
func Moments(beats []commentary.Beat, names [2]string) []Moment {
	out := []Moment{{EventSeq: 0, Label: "before the game", Facts: []string{
		fmt.Sprintf("%s and %s are about to play. No cards have been played yet.", names[0], names[1])}}}
	for _, b := range beats {
		for _, k := range b.Kinds {
			if k == "go" {
				out = append(out, Moment{EventSeq: b.EventSeq, Label: fmt.Sprintf("turn %d, just after a go call", b.Turn), Facts: b.Facts})
				break
			}
		}
	}
	return out
}

const instructions = `You are a spectator at a Go-Stop (Matgo) game in the Hwatu Arena.
Predict who will win. Calling go raises the stakes: the caller pays double if
they then lose (go-bak), and the opponent can still win by reaching the target
score and stopping. Answer in character, but think about the game.

Reply with JSON only:
{"winner": "<one player's name>", "confidence": <0.5 to 1>, "reason": "<one short sentence>"}
confidence is how sure you are that your choice wins: 0.5 is a coin toss, 1 is certain.`

// Check returns what is wrong with a prediction, or "" if it is valid.
func Check(winner string, confidence float64, names [2]string) string {
	if winner != names[0] && winner != names[1] {
		return fmt.Sprintf("winner must be %q or %q", names[0], names[1])
	}
	if confidence < 0.5 || confidence > 1 {
		return "confidence must be between 0.5 and 1"
	}
	return ""
}

// Predict asks one spectator at one moment, with one retry for an invalid answer.
func Predict(ctx context.Context, c commentary.Chatter, model string, spectator agents.Persona,
	players [2]agents.Persona, m Moment) Prediction {

	names := [2]string{players[0].Name, players[1].Name}
	var b strings.Builder
	b.WriteString("Players:\n")
	for _, p := range players {
		fmt.Fprintf(&b, "- %s (%s), %d, %s player. %s\n", p.Name, p.Korean, p.Age, p.Skill, p.About)
	}
	fmt.Fprintf(&b, "\nNow: %s.\n", m.Label)
	for _, f := range m.Facts {
		fmt.Fprintf(&b, "- %s\n", f)
	}
	msgs := []agents.Message{
		{Role: "system", Content: spectator.Prompt() + "\n\n" + instructions},
		{Role: "user", Content: b.String()},
	}

	p := Prediction{Spectator: spectator.Name, EventSeq: m.EventSeq}
	for range 2 {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		start := time.Now()
		reply, err := c.Chat(ctx, model, msgs, "json", "low")
		cancel()
		try := arena.Attempt{Reply: reply, Ms: time.Since(start).Milliseconds()}
		var ans struct {
			Winner     string  `json:"winner"`
			Confidence float64 `json:"confidence"`
			Reason     string  `json:"reason"`
		}
		switch {
		case err != nil:
			try.Problem = "no reply: " + err.Error()
		case json.Unmarshal([]byte(strings.TrimSpace(reply)), &ans) != nil:
			try.Problem = "that was not valid JSON"
		default:
			try.Problem = Check(ans.Winner, ans.Confidence, names)
		}
		p.Tries = append(p.Tries, try)
		if try.Problem == "" {
			p.Winner, p.Confidence, p.Reason = ans.Winner, ans.Confidence, ans.Reason
			return p
		}
		msgs = append(msgs,
			agents.Message{Role: "assistant", Content: reply},
			agents.Message{Role: "user", Content: "Invalid answer: " + try.Problem + ". Reply again with JSON only."})
	}
	return p
}

// Brier scores a forecast once the winner is known: 0 is a perfect forecast,
// 0.25 is what always saying "50/50" earns, 1 is certain and wrong.
// ok is false when there is nothing to score (no valid prediction, or nagari).
func Brier(p Prediction, winner string) (score float64, ok bool) {
	if p.Winner == "" || winner == "" {
		return 0, false
	}
	prob := p.Confidence // the forecast chance that the predicted player wins
	outcome := 0.0
	if p.Winner == winner {
		outcome = 1
	}
	return (prob - outcome) * (prob - outcome), true
}

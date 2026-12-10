package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"hwatu-ai/arena"
	"hwatu-ai/game"
)

// Stats counts how an agent behaved, for the evaluators.
type Stats struct {
	Decisions   int           // times the model was asked
	Retries     int           // extra attempts after a bad answer
	BadJSON     int           // answers that were not valid JSON
	UnknownMove int           // answers naming a move that was not offered
	Failed      int           // decisions with no valid answer after all attempts
	Errors      int           // network or server errors
	Thinking    time.Duration // total time waiting for the model
}

// Agent is a language model playing as a persona. It satisfies arena.Player
// because *Agent has Name and Choose methods. Its methods use a pointer
// receiver (a *Agent) because they update Stats and Reasons.
type Agent struct {
	Persona  Persona
	Model    string
	Client   *Ollama
	Think    any  // reasoning effort, e.g. "low"; nil for models without it
	Strict   bool // constrain answers to the legal move IDs with a JSON schema
	Attempts int  // tries per decision, including the first
	Timeout  time.Duration
	Stats    Stats
	Reasons  []string // the model's stated reason for each decision, for commentary later

	last *arena.Explanation // the latest decision, until the arena collects it
}

// Explain hands the arena the model's own account of the last decision: every
// raw reply, why any were rejected, and timings. It satisfies arena.Explainer.
func (a *Agent) Explain() *arena.Explanation {
	ex := a.last
	a.last = nil
	return ex
}

// New returns an agent with sensible defaults.
func New(p Persona, model string, client *Ollama) *Agent {
	return &Agent{Persona: p, Model: model, Client: client, Think: "low", Attempts: 3, Timeout: 2 * time.Minute}
}

// Name is unique per persona, persona version and model, so results never mix,
// e.g. "halmeoni (v2, gpt-oss:20b)". Version 1 results were saved without a
// version, as "halmeoni (gpt-oss:20b)".
func (a *Agent) Name() string {
	return fmt.Sprintf("%s (v%d, %s)", a.Persona.Name, a.Persona.Version, a.Model)
}

type answer struct {
	Move   string `json:"move"`
	Reason string `json:"reason"`
}

// Choose asks the model for a move. A move with only one option is played
// without asking. If every attempt fails it returns an empty Move, which the
// arena counts as illegal and replaces with a legal one.
//
// The flow: describe the game in text → ask the model → read its JSON →
// check the move is on the list → if not, explain the mistake and ask again.
func (a *Agent) Choose(v game.View, legal []game.Move) game.Move {
	a.last = &arena.Explanation{Model: a.Model, Attempts: []arena.Attempt{}}
	if len(legal) == 1 {
		return legal[0] // no real choice, so no need to wait for the model
	}
	a.Stats.Decisions++
	ids := make([]string, len(legal)) // m1, m2, ... one ID per legal move
	for i := range legal {
		ids[i] = moveID(i)
	}
	// "any" is Go's "unknown"/"any" type: it can hold a string or a map.
	// Plain "json" asks for any valid JSON. Strict mode sends a JSON schema
	// whose "enum" lists the legal IDs, so the model cannot name another move.
	var format any = "json"
	if a.Strict {
		format = map[string]any{
			"type": "object",
			"properties": map[string]any{
				"move":   map[string]any{"type": "string", "enum": ids},
				"reason": map[string]any{"type": "string"},
			},
			"required": []string{"move", "reason"},
		}
	}
	// The system message sets who the model is (rules + persona); the user
	// message is this particular situation.
	msgs := []Message{
		{Role: "system", Content: rulesSummary + "\n\n" + a.Persona.Prompt()},
		{Role: "user", Content: buildPrompt(v, legal)},
	}

	for attempt := range a.Attempts {
		// A context carries a deadline: if the model takes longer than
		// Timeout, the request is cancelled. cancel() frees it afterwards.
		if attempt > 0 {
			a.Stats.Retries++
		}
		ctx, cancel := context.WithTimeout(context.Background(), a.Timeout)
		start := time.Now()
		reply, err := a.Client.Chat(ctx, a.Model, msgs, format, a.Think)
		took := time.Since(start)
		a.Stats.Thinking += took
		cancel()
		if err != nil {
			a.Stats.Errors++
			a.last.Attempts = append(a.last.Attempts, arena.Attempt{Problem: "no reply: " + err.Error(), Ms: took.Milliseconds()})
			continue
		}

		problem := ""
		var ans answer
		// Unmarshal fills ans from the JSON text; &ans passes a pointer so it
		// can write into it. Any failure means the model did not reply in JSON.
		if err := json.Unmarshal([]byte(strings.TrimSpace(reply)), &ans); err != nil {
			a.Stats.BadJSON++
			problem = "that was not valid JSON"
		} else {
			for i, id := range ids {
				if ans.Move == id {
					a.Reasons = append(a.Reasons, ans.Reason)
					a.last.Reason = ans.Reason
					a.last.Attempts = append(a.last.Attempts, arena.Attempt{Reply: reply, Ms: took.Milliseconds()})
					return legal[i]
				}
			}
			a.Stats.UnknownMove++
			problem = fmt.Sprintf("%q is not one of the offered moves (%s)", ans.Move, strings.Join(ids, ", "))
		}
		a.last.Attempts = append(a.last.Attempts, arena.Attempt{Reply: reply, Problem: problem, Ms: took.Milliseconds()})
		// Show the model its mistake and ask again.
		msgs = append(msgs,
			Message{Role: "assistant", Content: reply},
			Message{Role: "user", Content: "Invalid answer: " + problem + ". Reply again with JSON only."})
	}
	a.Stats.Failed++
	return game.Move{}
}

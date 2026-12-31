package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/view"
)

// Stats counts how an agent behaved, for the evaluators.
type Stats struct {
	Decisions   int            // times the model was asked
	Retries     int            // extra attempts after a bad answer
	BadJSON     int            // answers that were not valid JSON
	UnknownMove int            // answers naming a move that was not offered
	Failed      int            // decisions with no valid answer after all attempts
	Errors      int            // network or server errors
	Thinking    time.Duration  // total time waiting for the model
	ToolCalls   map[string]int // with Tools on: calls of each tool, play_move included
	TextAnswers int            // with Tools on: moves written as JSON text instead of calling play_move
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
	Tools    bool // offer view.GameTools; the model answers by calling play_move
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
// With Tools on, ", tools" is added: playing with tools is a different player.
func (a *Agent) Name() string {
	if a.Tools {
		return fmt.Sprintf("%s (v%d, %s, tools)", a.Persona.Name, a.Persona.Version, a.Model)
	}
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
		ids[i] = view.MoveID(i)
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
	if a.Tools {
		return a.chooseWithTools(v, legal, []Message{
			{Role: "system", Content: view.RulesSummary + "\n\n" + a.Persona.Prompt()},
			{Role: "user", Content: view.Situation(v, legal) + toolsReply},
		})
	}
	msgs := []Message{
		{Role: "system", Content: view.RulesSummary + "\n\n" + a.Persona.Prompt()},
		{Role: "user", Content: view.Situation(v, legal) + jsonReply},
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

// maxToolSteps bounds one decision: each step is one model reply, which may
// call several tools. On the last step only play_move is offered.
const maxToolSteps = 6

// chooseWithTools is the agent loop: ask the model → run the tools it calls
// → send back the results → repeat, until it calls play_move with a move
// that was offered. Every reply and every tool call is kept in a.last.
func (a *Agent) chooseWithTools(v game.View, legal []game.Move, msgs []Message) game.Move {
	if a.Stats.ToolCalls == nil {
		a.Stats.ToolCalls = map[string]int{}
	}
	tools := view.GameTools
	for step := range maxToolSteps {
		if step == maxToolSteps-1 {
			tools = []view.Tool{view.GameTools[len(view.GameTools)-1]} // play_move only: time to decide
		}
		ctx, cancel := context.WithTimeout(context.Background(), a.Timeout)
		start := time.Now()
		reply, err := a.Client.ChatTools(ctx, a.Model, msgs, tools, a.Think)
		took := time.Since(start)
		a.Stats.Thinking += took
		cancel()
		if err != nil {
			a.Stats.Errors++
			a.Stats.Retries++
			a.last.Attempts = append(a.last.Attempts, arena.Attempt{Problem: "no reply: " + err.Error(), Ms: took.Milliseconds()})
			continue
		}
		att := arena.Attempt{Reply: reply.Content, Ms: took.Milliseconds()}
		if len(reply.ToolCalls) == 0 {
			// Models sometimes write the answer instead of calling play_move.
			// A valid one is accepted, and counted, rather than asked again.
			if ans, i, ok := textAnswer(reply.Content, len(legal)); ok {
				a.Stats.TextAnswers++
				a.last.Attempts = append(a.last.Attempts, att)
				a.last.Reason = ans.Reason
				a.Reasons = append(a.Reasons, ans.Reason)
				return legal[i]
			}
			a.Stats.Retries++
			att.Problem = "no tool was called"
			a.last.Attempts = append(a.last.Attempts, att)
			msgs = append(msgs, Message{Role: "assistant", Content: reply.Content},
				Message{Role: "user", Content: "Call " + view.PlayMove + " now with one move id from the list."})
			continue
		}

		msgs = append(msgs, Message{Role: "assistant", Content: reply.Content, ToolCalls: reply.ToolCalls})
		for _, call := range reply.ToolCalls {
			name, args := call.Function.Name, argsObject(call.Function.Arguments)
			a.Stats.ToolCalls[name]++
			use := arena.ToolUse{Name: name, Args: args}
			if name == view.PlayMove {
				var ans answer
				if err := json.Unmarshal(args, &ans); err != nil {
					a.Stats.BadJSON++
					use.Error = "the arguments were not a JSON object with move and reason"
				} else if i := view.MoveIndex(ans.Move, len(legal)); i < 0 {
					a.Stats.UnknownMove++
					use.Error = fmt.Sprintf("%q is not one of the offered moves", ans.Move)
				} else {
					att.Tools = append(att.Tools, use)
					a.last.Attempts = append(a.last.Attempts, att)
					a.last.Reason = ans.Reason
					a.Reasons = append(a.Reasons, ans.Reason)
					return legal[i]
				}
			} else if result, err := view.RunTool(name, args, v, legal); err != nil {
				use.Error = err.Error()
			} else {
				use.Result = result
			}
			att.Tools = append(att.Tools, use)
			content := use.Result
			if use.Error != "" {
				b, _ := json.Marshal(map[string]string{"error": use.Error})
				content = string(b)
			}
			msgs = append(msgs, Message{Role: "tool", ToolName: name, Content: content})
		}
		if slices.ContainsFunc(att.Tools, func(u arena.ToolUse) bool { return u.Error != "" }) {
			att.Problem = "a tool call was refused"
			a.Stats.Retries++
		}
		a.last.Attempts = append(a.last.Attempts, att)
	}
	a.Stats.Failed++
	return game.Move{}
}

// textAnswer reads a {"move", "reason"} object out of reply text, even one
// wrapped in words or a code block, and finds its move among n offered.
func textAnswer(text string, n int) (answer, int, bool) {
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return answer{}, -1, false
	}
	var ans answer
	if json.Unmarshal([]byte(text[start:end+1]), &ans) != nil {
		return answer{}, -1, false
	}
	i := view.MoveIndex(ans.Move, n)
	return ans, i, i >= 0
}

// argsObject accepts tool arguments as a JSON object, or as a string holding
// one, which some models send instead.
func argsObject(raw json.RawMessage) json.RawMessage {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return json.RawMessage(s)
	}
	if len(raw) == 0 {
		return json.RawMessage("{}")
	}
	return raw
}

// How the agent is asked to answer: JSON text, or a call to the play_move tool.
const (
	jsonReply  = "\nReply with JSON only: {\"move\": \"<one move id from the list>\", \"reason\": \"<one short sentence>\"}"
	toolsReply = "\nYou may use the tools to count unseen cards, preview a move or check a pile's points. " +
		"When you have decided, call " + view.PlayMove + " with one move id from the list and a short reason in character."
)

package commentary

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"hwatu-ai/agents"
	"hwatu-ai/arena"
)

// Chatter is anything that can answer a chat, like agents.Ollama. Tests use a fake.
type Chatter interface {
	Chat(ctx context.Context, model string, msgs []agents.Message, format, think any) (string, error)
}

// Status says what happened to a line.
type Status string

const (
	OK        Status = "ok"        // passed the check first time
	Rewritten Status = "rewritten" // failed once, passed after one rewrite
	Dropped   Status = "dropped"   // still failed after the rewrite, or never written: not shown
)

// Result is a line, where it belongs in the replay, and what the checker said.
type Result struct {
	Line
	EventSeq int      `json:"eventSeq"`
	Facts    []string `json:"facts"` // what the line was checked against
	Status   Status   `json:"status"`
	Problems []string `json:"problems,omitempty"` // why it was rewritten or dropped
}

// Commentary is everything one commentator said about one game.
type Commentary struct {
	Commentator string          `json:"commentator"`
	Model       string          `json:"model"`
	Results     []Result        `json:"lines"`
	Calls       []arena.Attempt `json:"calls"` // every raw reply, with timings
}

const instructions = `You are the commentator for a Go-Stop (Matgo) game in the Hwatu Arena.
Write one commentary line for each moment below, in English and in Korean.

Rules:
- Use only the facts given for that moment. Never invent cards, scores or events.
- Use a number only if it appears in that moment's facts.
- Players' own words are quoted as they said them and can be wrong; you may
  react to them, but never repeat their numbers as facts.
- React like a live commentator: what this moment means, a feeling, an
  opinion. Do not recite every fact, and say the score only when it matters.
- Stay in character: your personality and your history with the players show.
- One or two short spoken sentences per language. The Korean says the same
  thing as the English, naturally, not word for word.
- The English line is plain English for viewers who do not know Korean:
  "the December bright", "junk", "go", "stop".
- The Korean line uses the words Korean players use, never translations of
  the English: 광 (bright), 열끗 (animal), 띠 (ribbon), 피 (junk), 쌍피 (double
  junk), 싹쓸이 (sweep), 피를 뺏다 (take a junk card), 고 (go), 스톱 (stop),
  점 (points), 고박 (go-bak), 피박, 광박, 뻑, 나가리. Cards by month: 12월 광.
  Call the players as their family does (삼촌, 이모, ...).

Reply with JSON only:
{"lines": [{"beat": "b1", "en": "...", "ko": "..."}, ...]}`

// Commentate writes and checks commentary for the beats of one game.
// players gives each seat's persona so the commentator knows who is who.
func Commentate(ctx context.Context, c Chatter, model string, commentator agents.Persona,
	players [2]agents.Persona, beats []Beat) (Commentary, error) {

	out := Commentary{Commentator: commentator.Name, Model: model}
	msgs := []agents.Message{
		{Role: "system", Content: commentator.Prompt() + "\n\n" + instructions},
		{Role: "user", Content: describe(players, beats)},
	}
	byID := map[string]Beat{}
	for _, b := range beats {
		byID[b.ID] = b
	}

	lines, reply, err := ask(ctx, c, model, msgs, &out)
	if err != nil {
		return out, err
	}
	results := map[string]*Result{}
	var failed []string
	for _, b := range beats {
		r := &Result{Line: Line{Beat: b.ID}, EventSeq: b.EventSeq, Facts: b.Facts, Status: Dropped, Problems: []string{"no line was written"}}
		if l, ok := lines[b.ID]; ok {
			r.Line = l
			if p := Check(l, b); p == nil {
				r.Status, r.Problems = OK, nil
			} else {
				r.Problems = p
			}
		}
		results[b.ID] = r
		if r.Status != OK {
			failed = append(failed, fmt.Sprintf("%s: %s", b.ID, strings.Join(r.Problems, "; ")))
		}
	}

	// One rewrite for the lines that failed, told exactly why.
	if len(failed) > 0 {
		msgs = append(msgs,
			agents.Message{Role: "assistant", Content: reply},
			agents.Message{Role: "user", Content: "These lines failed the fact check:\n" + strings.Join(failed, "\n") +
				"\nRewrite only these moments, using only their facts. Same JSON shape."})
		again, _, err := ask(ctx, c, model, msgs, &out)
		if err == nil {
			for id, l := range again {
				r, ok := results[id]
				if !ok || r.Status == OK {
					continue
				}
				l.Beat = id
				if p := Check(l, byID[id]); p == nil {
					r.Line, r.Status = l, Rewritten
				} else {
					r.Problems = p
				}
			}
		}
	}
	for _, b := range beats {
		out.Results = append(out.Results, *results[b.ID])
	}
	return out, nil
}

// ask sends the conversation and reads {"lines": [...]} keyed by beat ID.
func ask(ctx context.Context, c Chatter, model string, msgs []agents.Message, out *Commentary) (map[string]Line, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	start := time.Now()
	reply, err := c.Chat(ctx, model, msgs, "json", "low")
	call := arena.Attempt{Reply: reply, Ms: time.Since(start).Milliseconds()}
	if err != nil {
		call.Problem = "no reply: " + err.Error()
		out.Calls = append(out.Calls, call)
		return nil, "", err
	}
	var ans struct {
		Lines []Line `json:"lines"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(reply)), &ans); err != nil {
		call.Problem = "not valid JSON"
		out.Calls = append(out.Calls, call)
		return nil, reply, fmt.Errorf("commentary was not valid JSON: %w", err)
	}
	out.Calls = append(out.Calls, call)
	lines := map[string]Line{}
	for _, l := range ans.Lines {
		if _, dup := lines[l.Beat]; !dup {
			lines[l.Beat] = l
		}
	}
	return lines, reply, nil
}

// describe lists the players and the moments for the commentator.
func describe(players [2]agents.Persona, beats []Beat) string {
	var b strings.Builder
	b.WriteString("Players:\n")
	for _, p := range players {
		fmt.Fprintf(&b, "- %s (%s), %d, %s player. %s\n", p.Name, p.Korean, p.Age, p.Skill, p.About)
	}
	b.WriteString("\nScoring reminder: a single bright scores nothing on its own; points come from sets.\n\nMoments:\n")
	for _, bt := range beats {
		label := fmt.Sprintf("turn %d", bt.Turn)
		if bt.Turn < 0 {
			label = "result"
		}
		fmt.Fprintf(&b, "\n%s (%s)\n", bt.ID, label)
		for _, f := range bt.Facts {
			fmt.Fprintf(&b, "  fact: %s\n", f)
		}
		for _, r := range bt.Reasons {
			fmt.Fprintf(&b, "  player's own words: %s\n", r)
		}
	}
	return b.String()
}

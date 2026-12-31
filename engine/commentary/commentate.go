package commentary

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/arena"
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

	JudgeModel string          `json:"judgeModel,omitempty"` // empty when no judge was used
	JudgeCalls []arena.Attempt `json:"judgeCalls,omitempty"`
}

// Config says which models write and judge the commentary.
type Config struct {
	Chat        Chatter
	Model       string // writes the lines
	JudgeModel  string // checks each line's meaning against its facts; empty skips the judge
	JudgeEffort string // the judge's reasoning effort; empty means "high"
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
//
// Every line passes two checks: Check (numbers, game terms, languages) and,
// if cfg.JudgeModel is set, a judge model reading it against its facts.
// Lines that fail either are sent back once with the reasons; lines that
// fail again are dropped and kept with their problems.
func Commentate(ctx context.Context, cfg Config, commentator agents.Persona,
	players [2]agents.Persona, beats []Beat) (Commentary, error) {

	out := Commentary{Commentator: commentator.Name, Model: cfg.Model, JudgeModel: cfg.JudgeModel}
	people := People(commentator, players)
	msgs := []agents.Message{
		{Role: "system", Content: commentator.Prompt() + "\n\n" + instructions},
		{Role: "user", Content: describe(players, beats)},
	}
	byID := map[string]Beat{}
	results := map[string]*Result{}
	for _, b := range beats {
		byID[b.ID] = b
		results[b.ID] = &Result{Line: Line{Beat: b.ID}, EventSeq: b.EventSeq, Facts: b.Facts,
			Status: Dropped, Problems: []string{"no line was written"}}
	}

	// review checks new lines; those that pass both checks get the given status.
	review := func(lines map[string]Line, pass Status) error {
		var candidates []Line
		for _, b := range beats {
			l, ok := lines[b.ID]
			if !ok {
				continue
			}
			l.Beat = b.ID
			r := results[b.ID]
			if p := Check(l, b); p != nil {
				r.Problems = p
				continue
			}
			candidates = append(candidates, l)
		}
		if len(candidates) == 0 {
			return nil
		}
		verdicts := map[string]Verdict{}
		if cfg.JudgeModel != "" {
			v, err := judgeTwice(ctx, cfg, people, byID, candidates, &out)
			if err != nil {
				return err
			}
			verdicts = v
		}
		for _, l := range candidates {
			r := results[l.Beat]
			if v, judged := verdicts[l.Beat]; judged && !v.Supported {
				r.Problems = []string{"judge: " + v.Reason}
				continue
			}
			if pass == OK {
				r.Problems = nil // a rewritten line keeps the reasons it was sent back
			}
			r.Line, r.Status = l, pass
		}
		return nil
	}

	lines, reply, err := ask(ctx, cfg.Chat, cfg.Model, msgs, &out)
	if err != nil {
		return out, err
	}
	if err := review(lines, OK); err != nil {
		return out, err
	}

	// One rewrite for the lines that failed, told exactly why.
	var failed []string
	for _, b := range beats {
		if r := results[b.ID]; r.Status != OK {
			failed = append(failed, fmt.Sprintf("%s: %s", b.ID, strings.Join(r.Problems, "; ")))
		}
	}
	if len(failed) > 0 {
		msgs = append(msgs,
			agents.Message{Role: "assistant", Content: reply},
			agents.Message{Role: "user", Content: "These lines failed the fact check:\n" + strings.Join(failed, "\n") +
				"\nRewrite only these moments, using only their facts. Same JSON shape."})
		again, _, err := ask(ctx, cfg.Chat, cfg.Model, msgs, &out)
		if err == nil {
			for id := range again {
				if r, ok := results[id]; !ok || r.Status == OK {
					delete(again, id) // only the failed moments may be replaced
				}
			}
			if err := review(again, Rewritten); err != nil {
				return out, err
			}
		}
	}
	for _, b := range beats {
		out.Results = append(out.Results, *results[b.ID])
	}
	return out, nil
}

// judgeTwice asks the judge, and asks once more if its reply cannot be read.
func judgeTwice(ctx context.Context, cfg Config, people string, beats map[string]Beat, lines []Line, out *Commentary) (map[string]Verdict, error) {
	var err error
	for range 2 {
		var v map[string]Verdict
		var call arena.Attempt
		effort := cfg.JudgeEffort
		if effort == "" {
			effort = "high"
		}
		v, call, err = Judge(ctx, cfg.Chat, cfg.JudgeModel, effort, people, beats, lines)
		out.JudgeCalls = append(out.JudgeCalls, call)
		if err == nil {
			return v, nil
		}
	}
	return nil, err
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

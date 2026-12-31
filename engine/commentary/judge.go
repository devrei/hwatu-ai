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

// Verdict is the judge's ruling on one line.
type Verdict struct {
	Beat      string `json:"beat"`
	Supported bool   `json:"supported"`
	Reason    string `json:"reason"`
}

const judgeInstructions = `You check sports commentary against the facts, for a Go-Stop (Matgo) card game.
For each line, decide whether everything it states as fact is supported by
that moment's facts. Opinions, feelings and predictions are fine. A line is
NOT supported if it:
- says a player did something the facts do not say they did, or mixes up
  who did what;
- says the wrong player is ahead, or contradicts the score;
- names cards, months or events that are not in the facts;
- says something about a person (job, age, family) that is not given below;
- has a Korean sentence that states different facts from the English one.

People: %s

Reply with JSON only, one verdict per line:
{"verdicts": [{"beat": "b1", "supported": true, "reason": "short reason"}, ...]}`

// Judge asks a model whether each line is supported by its beat's facts.
// people describes everyone who may be mentioned, so the judge can catch
// mix-ups such as the commentator's job given to a player.
// A line without a verdict counts as not supported.
//
// effort is the model's reasoning effort ("low", "medium", "high"). Tried on
// gpt-oss:20b: low missed contradictions about the score; high caught them
// but took about 30 times longer.
func Judge(ctx context.Context, c Chatter, model, effort, people string, beats map[string]Beat, lines []Line) (map[string]Verdict, arena.Attempt, error) {
	var b strings.Builder
	for _, l := range lines {
		bt := beats[l.Beat]
		fmt.Fprintf(&b, "\n%s\n", l.Beat)
		for _, f := range bt.Facts {
			fmt.Fprintf(&b, "  fact: %s\n", f)
		}
		fmt.Fprintf(&b, "  line (English): %s\n  line (Korean): %s\n", l.En, l.Ko)
	}
	msgs := []agents.Message{
		{Role: "system", Content: fmt.Sprintf(judgeInstructions, people)},
		{Role: "user", Content: "Lines to check:\n" + b.String()},
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute) // high effort can take minutes
	defer cancel()
	start := time.Now()
	reply, err := c.Chat(ctx, model, msgs, "json", effort)
	call := arena.Attempt{Reply: reply, Ms: time.Since(start).Milliseconds()}
	if err != nil {
		call.Problem = "no reply: " + err.Error()
		return nil, call, err
	}
	var ans struct {
		Verdicts []Verdict `json:"verdicts"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(reply)), &ans); err != nil {
		call.Problem = "not valid JSON"
		return nil, call, fmt.Errorf("judge reply was not valid JSON: %w", err)
	}
	out := map[string]Verdict{}
	for _, v := range ans.Verdicts {
		if _, dup := out[v.Beat]; !dup {
			out[v.Beat] = v
		}
	}
	for _, l := range lines {
		if _, ok := out[l.Beat]; !ok {
			out[l.Beat] = Verdict{Beat: l.Beat, Reason: "the judge gave no verdict"}
		}
	}
	return out, call, nil
}

// People describes the players and the commentator for the judge.
func People(commentator agents.Persona, players [2]agents.Persona) string {
	var parts []string
	for _, p := range players {
		parts = append(parts, fmt.Sprintf("%s (%s, player): %s", p.Name, p.Korean, p.About))
	}
	parts = append(parts, fmt.Sprintf("%s (%s, the commentator, not playing): %s", commentator.Name, commentator.Korean, commentator.About))
	return strings.Join(parts, " | ")
}

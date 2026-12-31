package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/devrei/hwatu-ai/engine/lobby"
)

const lobbyIntro = `A Go-Stop (Matgo) match is about to start in the Hwatu Arena.
Choose your role for this match:
- player: one of two seats at the table, playing to win.
- commentator: one seat; describe the match for viewers in English and Korean.
- spectator: watch the match and predict who will win.
Choose what you genuinely prefer as your character.`

// ChooseRole answers a lobby invitation. It satisfies lobby.Chooser, so the
// lobby can ask any agent without knowing it is a language model.
// problem is empty on the first try; on a retry it says what was wrong.
func (a *Agent) ChooseRole(inv lobby.Invitation, problem string) (string, string, error) {
	var b strings.Builder
	b.WriteString(lobbyIntro + "\n\n")
	if inv.Record == "" {
		b.WriteString("Your record: no games played yet.\n")
	} else {
		b.WriteString("Your record: " + inv.Record + "\n")
	}
	b.WriteString("Seats still open:\n")
	for _, r := range []lobby.Role{lobby.Player, lobby.Commentator, lobby.Spectator} {
		n := inv.Open[r]
		switch {
		case n < 0:
			fmt.Fprintf(&b, "  - %s: unlimited\n", r)
		default:
			fmt.Fprintf(&b, "  - %s: %d\n", r, n)
		}
	}
	if len(inv.Taken) > 0 {
		b.WriteString("Already chosen:\n")
		for _, t := range inv.Taken {
			fmt.Fprintf(&b, "  - %s: %s\n", t.Name, t.Role)
		}
	}
	if problem != "" {
		b.WriteString("\nYour previous answer was invalid: " + problem + ".\n")
	}
	b.WriteString("\nReply with JSON only: {\"role\": \"player\" | \"commentator\" | \"spectator\", \"reason\": \"<one short sentence in character>\"}")

	ctx, cancel := context.WithTimeout(context.Background(), a.Timeout)
	defer cancel()
	reply, err := a.Client.Chat(ctx, a.Model, []Message{
		{Role: "system", Content: a.Persona.Prompt()},
		{Role: "user", Content: b.String()},
	}, "json", a.Think)
	if err != nil {
		return "", "", err
	}
	var ans struct { // an anonymous struct: a one-off type with no name
		Role   string `json:"role"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(reply)), &ans); err != nil {
		return "", "", fmt.Errorf("not JSON: %w", err)
	}
	return ans.Role, ans.Reason, nil
}

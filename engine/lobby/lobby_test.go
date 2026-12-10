package lobby

import (
	"errors"
	"testing"
)

// scripted answers with a fixed list of roles, one per attempt.
type scripted struct {
	name    string
	answers []string
	calls   int
}

func (s *scripted) Name() string { return s.name }

func (s *scripted) ChooseRole(Invitation, string) (string, string, error) {
	a := s.answers[min(s.calls, len(s.answers)-1)]
	s.calls++
	if a == "ERROR" {
		return "", "", errors.New("model unavailable")
	}
	return a, "because", nil
}

func agents(roles ...[]string) []Chooser {
	var out []Chooser
	for i, r := range roles {
		out = append(out, &scripted{name: string(rune('a' + i)), answers: r})
	}
	return out
}

func given(r Result) map[string]Role {
	out := map[string]Role{}
	for _, c := range r.Choices {
		out[c.Name] = c.Given
	}
	return out
}

func TestEveryoneGetsWhatTheyAskFor(t *testing.T) {
	r, err := Run(agents([]string{"player"}, []string{"player"}, []string{"commentator"}, []string{"spectator"}), nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Role{"a": Player, "b": Player, "c": Commentator, "d": Spectator}
	for name, role := range want {
		if given(r)[name] != role {
			t.Errorf("%s got %s, want %s", name, given(r)[name], role)
		}
	}
	if r.Commentator != "c" || len(r.Spectators) != 1 {
		t.Errorf("result %+v", r)
	}
}

func TestFullSeatsAndInventedRoles(t *testing.T) {
	// Three agents want to play; only two can. Whoever is asked last must be
	// told the seats are full and choose again.
	r, err := Run(agents(
		[]string{"player", "spectator"},
		[]string{"player", "spectator"},
		[]string{"player", "spectator"},
		[]string{"referee", "dealer"}, // invented roles twice: becomes a spectator
	), nil, 7)
	if err != nil {
		t.Fatal(err)
	}
	players, retried := 0, 0
	for _, c := range r.Choices {
		if c.Given == Player {
			players++
		}
		if c.Attempts == 2 {
			retried++
		}
	}
	if players != 2 || retried != 2 {
		t.Errorf("players %d, retried %d; choices %+v", players, retried, r.Choices)
	}
	if given(r)["d"] != Spectator {
		t.Errorf("agent with invented roles got %s", given(r)["d"])
	}
	// Rejected answers are kept with the reason they were refused.
	for _, c := range r.Choices {
		if len(c.Tries) != c.Attempts {
			t.Errorf("%s: %d tries for %d attempts", c.Name, len(c.Tries), c.Attempts)
		}
		if c.Name == "d" && (c.Tries[0].Asked != "referee" || c.Tries[0].Problem == "" || c.Tries[1].Asked != "dealer") {
			t.Errorf("invented roles not kept: %+v", c.Tries)
		}
	}
}

func TestDraftsSpectatorsWhenNobodyPlays(t *testing.T) {
	r, err := Run(agents([]string{"spectator"}, []string{"commentator"}, []string{"ERROR"}), nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	drafted := 0
	for _, c := range r.Choices {
		if c.Drafted {
			drafted++
		}
	}
	if drafted != 2 || r.Players[0] == "" || r.Players[1] == "" {
		t.Errorf("drafted %d, players %v", drafted, r.Players)
	}
}

func TestNeedsTwoAgents(t *testing.T) {
	if _, err := Run(agents([]string{"player"}), nil, 1); err == nil {
		t.Error("one agent should not be enough")
	}
}

package agents

import (
	"strings"
	"testing"
)

func TestPersonasAreComplete(t *testing.T) {
	if len(PersonaNames) != len(Personas) {
		t.Fatalf("%d names listed, %d personas defined", len(PersonaNames), len(Personas))
	}
	for _, name := range PersonaNames {
		p, ok := Personas[name]
		switch {
		case !ok:
			t.Errorf("%s is listed but not defined", name)
		case p.Name != name:
			t.Errorf("persona %s has Name %q", name, p.Name)
		case p.Version < 2 || p.Age < 1 || p.About == "" || p.Korean == "":
			t.Errorf("%s is missing details: %+v", name, p)
		case p.Skill != Beginner && p.Skill != Intermediate && p.Skill != Skilled:
			t.Errorf("%s has unknown skill %q", name, p.Skill)
		}
	}
}

// TestRelationsGoBothWays: if A calls B family, B must call A family too.
func TestRelationsGoBothWays(t *testing.T) {
	for _, p := range Personas {
		for _, r := range p.Relations {
			other, ok := Personas[r.Other]
			if !ok {
				t.Errorf("%s knows %q, who does not exist", p.Name, r.Other)
				continue
			}
			found := false
			for _, back := range other.Relations {
				if back.Other == p.Name {
					found = true
					if back.Kind != r.Kind {
						t.Errorf("%s calls %s %s, but %s says %s", p.Name, r.Other, r.Kind, r.Other, back.Kind)
					}
				}
			}
			if !found {
				t.Errorf("%s knows %s, but not the other way round", p.Name, r.Other)
			}
		}
	}
}

func TestPromptMentionsRelations(t *testing.T) {
	p := Personas["rookie"].Prompt()
	for _, want := range []string{"19 years old", "beginner", "halmeoni: your grandmother"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q:\n%s", want, p)
		}
	}
}

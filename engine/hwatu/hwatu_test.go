package hwatu

import "testing"

// Tests live in files ending in _test.go and run with "go test ./...".
// Every function named TestXxx(t *testing.T) is one test. t.Errorf reports a
// failure and keeps going; t.Fatalf reports one and stops this test.

// TestDeckShape checks the deck matches the real one: 48 cards, 4 per month,
// 5 brights, 9 animals, 10 ribbons and 24 junk.
func TestDeckShape(t *testing.T) {
	cards := Deck()
	if len(cards) != 48 {
		t.Fatalf("deck has %d cards, want 48", len(cards))
	}
	perMonth := map[int]int{}
	perKind := map[Kind]int{}
	ids := map[string]bool{}
	for _, c := range cards {
		perMonth[c.Month]++
		perKind[c.Kind]++
		if ids[c.ID] {
			t.Errorf("duplicate ID %s", c.ID)
		}
		ids[c.ID] = true
	}
	for m := 1; m <= 12; m++ {
		if perMonth[m] != 4 {
			t.Errorf("month %d has %d cards, want 4", m, perMonth[m])
		}
	}
	want := map[Kind]int{Bright: 5, Animal: 9, Ribbon: 10, Junk: 22, DoubleJunk: 2}
	for k, n := range want {
		if perKind[k] != n {
			t.Errorf("%s: %d cards, want %d", k, perKind[k], n)
		}
	}
}

func TestCheck(t *testing.T) {
	// Each test case is a row in this table; t.Run gives each its own name.
	tests := []struct {
		name         string
		in           []Detection
		wantCards    int
		wantProblems int
	}{
		{"valid cards", []Detection{{1, "bright"}, {8, "animal"}, {11, "double_junk"}}, 3, 0},
		{"month out of range", []Detection{{13, "junk"}}, 0, 1},
		{"unknown kind", []Detection{{1, "joker"}}, 0, 1},
		{"card that does not exist", []Detection{{8, "ribbon"}}, 0, 1},
		{"two junk allowed", []Detection{{1, "junk"}, {1, "junk"}}, 2, 0},
		{"third junk is one too many", []Detection{{1, "junk"}, {1, "junk"}, {1, "junk"}}, 2, 1},
		{"one bright per month", []Detection{{3, "bright"}, {3, "bright"}}, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cards, problems := Check(tt.in)
			if len(cards) != tt.wantCards || len(problems) != tt.wantProblems {
				t.Errorf("got %d cards and %v, want %d cards and %d problems",
					len(cards), problems, tt.wantCards, tt.wantProblems)
			}
		})
	}
}

// pile builds cards from IDs so test cases stay short.
func pile(t *testing.T, ids ...string) []Card {
	t.Helper()
	byID := map[string]Card{}
	for _, c := range deck {
		byID[c.ID] = c
	}
	var out []Card
	for _, id := range ids {
		c, ok := byID[id]
		if !ok {
			t.Fatalf("no card %s", id)
		}
		out = append(out, c)
	}
	return out
}

func TestScorePile(t *testing.T) {
	tests := []struct {
		name  string
		ids   []string
		total int
	}{
		{"nothing", nil, 0},
		{"three brights", []string{"01-bright", "03-bright", "08-bright"}, 3},
		{"three brights with rain", []string{"01-bright", "03-bright", "12-bright"}, 2},
		{"four brights", []string{"01-bright", "03-bright", "08-bright", "12-bright"}, 4},
		{"five brights", []string{"01-bright", "03-bright", "08-bright", "11-bright", "12-bright"}, 15},
		{"godori plus nothing else", []string{"02-animal", "04-animal", "08-animal"}, 5},
		{"five animals with godori", []string{"02-animal", "04-animal", "08-animal", "05-animal", "06-animal"}, 6},
		{"red poem ribbons", []string{"01-ribbon", "02-ribbon", "03-ribbon"}, 3},
		{"rain ribbon is in no set", []string{"12-ribbon", "06-ribbon", "09-ribbon"}, 0},
		{"ten junk", []string{"01-junk-1", "01-junk-2", "02-junk-1", "02-junk-2", "03-junk-1",
			"03-junk-2", "04-junk-1", "04-junk-2", "05-junk-1", "05-junk-2"}, 1},
		{"double junk counts twice", []string{"11-double-junk", "12-double-junk", "01-junk-1",
			"01-junk-2", "02-junk-1", "02-junk-2", "03-junk-1", "03-junk-2"}, 1},
		// Eight junk + September animal as double junk = 10 junk = 1 point,
		// better than 1 lonely animal worth nothing.
		{"september animal swings to junk", []string{"09-animal", "01-junk-1", "01-junk-2",
			"02-junk-1", "02-junk-2", "03-junk-1", "03-junk-2", "04-junk-1", "04-junk-2"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ScorePile(pile(t, tt.ids...))
			if got.Total() != tt.total {
				t.Errorf("total %d, want %d (%+v)", got.Total(), tt.total, got)
			}
		})
	}
}

package tsgen

import (
	"encoding/json"
	"strings"
	"testing"
)

type colour string

const red colour = "red"

type inner struct {
	Note string `json:"note"`
}

type shape struct {
	inner                   // flattened into shape
	Name    string          `json:"name"`
	Colour  colour          `json:"colour"`
	Seat    int             `json:"seat" ts:"Seat"`
	Pair    [2]int          `json:"pair"`
	Tags    []string        `json:"tags,omitempty"`
	Next    *inner          `json:"next,omitempty"`
	Maybe   *inner          `json:"maybe"`
	Counts  map[string]int  `json:"counts"`
	Raw     json.RawMessage `json:"raw"`
	Untaged bool            // keyed by its Go name
	Hidden  string          `json:"-"`
	private int             // unexported: never written
	Odd     struct{ A int } `json:"odd"`
}

var cfg = Config{
	Header:  "// test\n",
	Enums:   []Enum{{Type: Of[colour](), Name: "Colour", Values: []string{"red", "blue"}, Doc: "A colour."}},
	Structs: []Named{{Type: Of[inner](), Name: "Inner", Doc: "Inner."}, {Type: Of[shape](), Name: "Shape", Doc: "A shape."}},
}

func TestGenerateFollowsEncodingJSON(t *testing.T) {
	got, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`export type Colour = "red" | "blue";`,
		"  note: string;\n  name: string;", // embedded fields come first, flattened
		"  colour: Colour;",
		"  seat: Seat;",
		"  pair: [number, number];",
		"  tags?: string[];",
		"  next?: Inner;",
		"  maybe: Inner | null;",
		"  counts: Record<string, number>;",
		"  raw: unknown;",
		"  Untaged: boolean;",
		"  odd: {\n    A: number;\n  };",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Hidden") || strings.Contains(got, "private") {
		t.Errorf("wrote a field encoding/json leaves out:\n%s", got)
	}
}

func TestGenerateRefusesWhatItCannotName(t *testing.T) {
	_, err := Generate(Config{Structs: []Named{{Type: Of[shape](), Name: "Shape"}}})
	if err == nil || !strings.Contains(err.Error(), "list it as an enum") {
		t.Errorf("an unlisted enum: %v", err)
	}
	_, err = Generate(Config{Enums: cfg.Enums, Structs: []Named{{Type: Of[shape](), Name: "Shape"}}})
	if err == nil || !strings.Contains(err.Error(), "not in the config") {
		t.Errorf("an unlisted struct: %v", err)
	}
}

func TestValidateAcceptsWhatJSONWrites(t *testing.T) {
	s := shape{Name: "x", Colour: red, Tags: []string{"a"}, Counts: map[string]int{}, Raw: json.RawMessage(`{"any":1}`)}
	b, _ := json.Marshal(s)
	if err := Validate(cfg, Of[shape](), b); err != nil {
		t.Error(err)
	}
}

func TestValidateFindsWhatTheTypesDeny(t *testing.T) {
	for _, c := range []struct{ name, json, want string }{
		{"a nil map is null", `{"note":"","name":"","colour":"red","seat":0,"pair":[1,2],"maybe":null,"counts":null,"raw":1,"Untaged":true,"odd":{"A":1}}`, "$.counts: null"},
		{"a wrong enum", `{"note":"","name":"","colour":"green","seat":0,"pair":[1,2],"maybe":null,"counts":{},"raw":1,"Untaged":true,"odd":{"A":1}}`, "not a Colour"},
		{"a short tuple", `{"note":"","name":"","colour":"red","seat":0,"pair":[1],"maybe":null,"counts":{},"raw":1,"Untaged":true,"odd":{"A":1}}`, "exactly 2"},
		{"a missing key", `{"note":"","name":"","colour":"red","seat":0,"pair":[1,2],"counts":{},"raw":1,"Untaged":true,"odd":{"A":1}}`, `no "maybe"`},
		{"an unknown key", `{"note":"","name":"","colour":"red","seat":0,"pair":[1,2],"maybe":null,"counts":{},"raw":1,"Untaged":true,"odd":{"A":1},"extra":1}`, `"extra" is not a key`},
	} {
		err := Validate(cfg, Of[shape](), []byte(c.json))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

func TestConstValuesReadsTheSource(t *testing.T) {
	got, err := ConstValues("testdata/enum", "colour")
	if err != nil || strings.Join(got, ",") != "red,blue" {
		t.Errorf("got %v, %v", got, err)
	}
}

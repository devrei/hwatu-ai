package spectate

import (
	"context"
	"math"
	"testing"

	"github.com/devrei/hwatu-ai/engine/agents"
	"github.com/devrei/hwatu-ai/engine/commentary"
)

type fake struct{ replies []string }

func (f *fake) Chat(context.Context, string, []agents.Message, any, any) (string, error) {
	r := f.replies[0]
	f.replies = f.replies[1:]
	return r, nil
}

var players = [2]agents.Persona{agents.Personas["gogo"], agents.Personas["imo"]}

func TestMomentsBeforeAndAfterEachGo(t *testing.T) {
	beats := []commentary.Beat{
		{EventSeq: 6, Turn: 3, Kinds: []string{"capture"}},
		{EventSeq: 31, Turn: 9, Kinds: []string{"sseul", "go"}, Facts: []string{"gogo called go"}},
		{EventSeq: 57, Turn: 17, Kinds: []string{"go"}},
		{EventSeq: 65, Turn: -1, Kinds: []string{"result"}},
	}
	m := Moments(beats, [2]string{"gogo", "imo"})
	if len(m) != 3 || m[0].EventSeq != 0 || m[1].EventSeq != 31 || m[2].EventSeq != 57 || m[1].Facts[0] != "gogo called go" {
		t.Errorf("moments %+v", m)
	}
}

func TestPredictRetriesThenAccepts(t *testing.T) {
	f := &fake{replies: []string{
		`{"winner":"gogo","confidence":80,"reason":"he is bold"}`, // a percentage, not 0.5 to 1
		`{"winner":"gogo","confidence":0.8,"reason":"he is bold"}`,
	}}
	p := Predict(context.Background(), f, "test", agents.Personas["professor"], players, Moment{Label: "before the game"})
	if p.Winner != "gogo" || p.Confidence != 0.8 || len(p.Tries) != 2 || p.Tries[0].Problem == "" {
		t.Errorf("prediction %+v", p)
	}
}

func TestPredictGivesUp(t *testing.T) {
	f := &fake{replies: []string{`{"winner":"halmeoni","confidence":0.9}`, `not json`}}
	p := Predict(context.Background(), f, "test", agents.Personas["rookie"], players, Moment{})
	if p.Winner != "" || len(p.Tries) != 2 {
		t.Errorf("prediction %+v", p)
	}
	if _, ok := Brier(p, "gogo"); ok {
		t.Error("no valid prediction, nothing to score")
	}
}

func TestBrier(t *testing.T) {
	for _, c := range []struct {
		winner string
		conf   float64
		actual string
		want   float64
	}{
		{"imo", 1, "imo", 0},       // certain and right
		{"imo", 0.5, "gogo", 0.25}, // coin toss
		{"gogo", 0.8, "imo", 0.64}, // confident and wrong
		{"imo", 0.7, "imo", 0.09},
	} {
		got, ok := Brier(Prediction{Winner: c.winner, Confidence: c.conf}, c.actual)
		if !ok || math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}

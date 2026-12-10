package commentary

import (
	"context"
	"strings"
	"testing"

	"hwatu-ai/agents"
)

// fake replies with the given texts in order, and records what it was sent.
type fake struct {
	replies []string
	sent    [][]agents.Message
}

func (f *fake) Chat(_ context.Context, _ string, msgs []agents.Message, _, _ any) (string, error) {
	f.sent = append(f.sent, msgs)
	r := f.replies[0]
	f.replies = f.replies[1:]
	return r, nil
}

func TestCommentateChecksRewritesAndDrops(t *testing.T) {
	beats := []Beat{
		{ID: "b1", EventSeq: 3, Numbers: []int{0, 1}},
		{ID: "b2", EventSeq: 9, Numbers: []int{7}, Terms: []string{"go"}},
		{ID: "b3", EventSeq: 20, Numbers: []int{8, 16}, Terms: []string{"go", "go-bak"}},
	}
	f := &fake{replies: []string{
		// b1 fine; b2 uses a number that is not in the facts; b3 missing.
		`{"lines":[{"beat":"b1","en":"A calm start.","ko":"차분한 출발입니다."},
		           {"beat":"b2","en":"Go at 9!","ko":"9점에서 고 선언!"}]}`,
		// The rewrite fixes b2; b3 is still wrong (a ppeok that never happened).
		`{"lines":[{"beat":"b2","en":"Go at 7!","ko":"7점에서 고 선언!"},
		           {"beat":"b3","en":"A ppeok seals it.","ko":"뻑으로 끝납니다."}]}`,
	}}
	p := agents.Personas
	c, err := Commentate(context.Background(), f, "test", p["neighbor"], [2]agents.Persona{p["gogo"], p["imo"]}, beats)
	if err != nil {
		t.Fatal(err)
	}
	want := []Status{OK, Rewritten, Dropped}
	for i, r := range c.Results {
		if r.Status != want[i] {
			t.Errorf("%s: %s, want %s (%v)", r.Beat, r.Status, want[i], r.Problems)
		}
	}
	if c.Results[1].En != "Go at 7!" || c.Results[2].Problems == nil || c.Results[0].EventSeq != 3 {
		t.Errorf("results %+v", c.Results)
	}
	if len(c.Calls) != 2 || len(f.sent) != 2 {
		t.Errorf("%d calls saved, %d sent", len(c.Calls), len(f.sent))
	}
	// The rewrite request names each failed line and why.
	last := f.sent[1][len(f.sent[1])-1].Content
	for _, want := range []string{"b2: the number 9", "b3: no line was written"} {
		if !strings.Contains(last, want) {
			t.Errorf("rewrite request %q lacks %q", last, want)
		}
	}
}

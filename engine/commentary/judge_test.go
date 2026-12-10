package commentary

import (
	"context"
	"strings"
	"testing"
)

func TestJudgeReadsVerdictsAndFillsGaps(t *testing.T) {
	beats := map[string]Beat{
		"b1": {ID: "b1", Facts: []string{"gogo captured the January bright (1월 광).", "Score after this turn: gogo 0, imo 0. The score is level."}},
		"b2": {ID: "b2", Facts: []string{"gogo won. imo pays 10 points."}},
	}
	lines := []Line{
		{Beat: "b1", En: "Gogo takes the January bright.", Ko: "삼촌이 1월 광을 잡습니다."},
		{Beat: "b2", En: "Another win for the seasoned carpenter.", Ko: "목수의 또 한 번의 승리."},
	}
	f := &fake{replies: []string{`{"verdicts":[{"beat":"b2","supported":false,"reason":"the carpenter is the commentator, not gogo"}]}`}}
	v, call, err := Judge(context.Background(), f, "test", "low", "gogo: restaurant owner | neighbor: retired carpenter", beats, lines)
	if err != nil {
		t.Fatal(err)
	}
	if v["b2"].Supported || !strings.Contains(v["b2"].Reason, "carpenter") {
		t.Errorf("b2 verdict %+v", v["b2"])
	}
	if v["b1"].Supported || v["b1"].Reason != "the judge gave no verdict" {
		t.Errorf("a missing verdict must count as not supported: %+v", v["b1"])
	}
	if call.Reply == "" {
		t.Error("the raw reply should be kept")
	}
	// The judge sees each line next to its own facts, and who everyone is.
	sent := f.sent[0][0].Content + f.sent[0][1].Content
	for _, want := range []string{"retired carpenter", "fact: gogo won", "line (Korean): 목수의"} {
		if !strings.Contains(sent, want) {
			t.Errorf("judge prompt lacks %q", want)
		}
	}
}

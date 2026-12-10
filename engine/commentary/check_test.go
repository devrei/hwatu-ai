package commentary

import (
	"strings"
	"testing"
)

var stopBeat = Beat{ID: "b5", Numbers: []int{2, 7, 8, 18}, Terms: []string{"go", "steal", "stop", "sweep"}}

func TestCheckAcceptsTrueLines(t *testing.T) {
	for _, l := range []Line{
		{En: "imo sweeps the table, steals a junk card and stops at 8!", Ko: "이모가 싹쓸이에 피 한 장까지 뺏고 8점에서 스톱!"},
		{En: "A quiet, patient finish from imo.", Ko: "이모의 침착한 마무리입니다."},
	} {
		if p := Check(l, stopBeat); p != nil {
			t.Errorf("%q: %v", l.En, p)
		}
	}
}

func TestCheckRejectsWrongNumbers(t *testing.T) {
	p := Check(Line{En: "imo stops at 9 points.", Ko: "이모가 9점에서 스톱."}, stopBeat)
	if len(p) != 1 || !strings.Contains(p[0], "9") {
		t.Errorf("got %v", p)
	}
}

func TestCheckRejectsTermsThatDidNotHappen(t *testing.T) {
	p := Check(Line{En: "A ppeok! And that's go-bak for gogo.", Ko: "뻑입니다!"}, stopBeat)
	if len(p) != 2 {
		t.Errorf("want ppeok and go-bak rejected, got %v", p)
	}
}

func TestCheckWantsKorean(t *testing.T) {
	if p := Check(Line{En: "Nice.", Ko: "Nice."}, stopBeat); len(p) != 1 {
		t.Errorf("got %v", p)
	}
}

func TestCheckIgnoresEverydayKorean(t *testing.T) {
	early := Beat{ID: "b1", Numbers: []int{0, 1}}
	// 최고 ("the best") and 고민 ("worry") contain 고 but are not a go call.
	if p := Check(Line{En: "What a start!", Ko: "최고의 출발이에요! 고민 없이 가져갑니다."}, early); p != nil {
		t.Errorf("got %v", p)
	}
	if p := Check(Line{En: "Bold!", Ko: "고를 외칩니다!"}, early); len(p) != 1 {
		t.Errorf("a go call before any go should be rejected, got %v", p)
	}
}

func TestCheckKeepsKoreanOutOfEnglish(t *testing.T) {
	early := Beat{ID: "b1", Numbers: []int{0, 1, 12}}
	if p := Check(Line{En: "Imo takes the 12월 광.", Ko: "이모가 12월 광을 잡습니다."}, early); len(p) != 1 {
		t.Errorf("got %v", p)
	}
}

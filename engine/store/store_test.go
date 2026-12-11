package store

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/commentary"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/lobby"
	"github.com/devrei/hwatu-ai/engine/spectate"
)

func TestSaveAndStandings(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "arena.db") // deleted automatically after the test
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ids := map[string]int64{}
	for _, name := range []string{"greedy", "random"} {
		if ids[name], err = s.Player(ctx, name, "bot"); err != nil {
			t.Fatal(err)
		}
	}
	tid, err := s.StartTournament(ctx, game.DefaultRules(), "test")
	if err != nil {
		t.Fatal(err)
	}

	var lastGame int64
	var lastEvents int
	a, b, err := arena.Tournament(50, game.DefaultRules(), arena.Greedy{}, arena.NewRandom(1), func(rec arena.Record) error {
		gid, err := s.SaveGame(ctx, tid, [2]int64{ids[rec.Seats[0]], ids[rec.Seats[1]]}, rec)
		lastGame, lastEvents = gid, len(rec.Events)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FinishTournament(ctx, tid); err != nil {
		t.Fatal(err)
	}

	got, err := s.Standings(ctx, tid)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]arena.Stats{a.Name: a, b.Name: b}
	if len(got) != 2 {
		t.Fatalf("standings %+v", got)
	}
	for _, st := range got {
		if st != want[st.Name] {
			t.Errorf("database says %+v, arena says %+v", st, want[st.Name])
		}
	}
	if n, err := s.EventCount(ctx, lastGame); err != nil || n != lastEvents {
		t.Errorf("saved %d events (err %v), want %d", n, err, lastEvents)
	}
}

func TestReopenKeepsDataAndSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "arena.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := s.Player(ctx, "greedy", "bot")
	s.Close()

	s, err = Open(path) // migrations must not run twice
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	again, err := s.Player(ctx, "greedy", "bot")
	if err != nil || again != first {
		t.Errorf("player id %d (err %v), want %d", again, err, first)
	}
}

func TestLobbyAndRecord(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "arena.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if rec, err := s.Record(ctx, "nobody"); err != nil || rec != "" {
		t.Errorf("record for unknown player: %q, %v", rec, err)
	}

	ids := map[string]int64{}
	for _, name := range []string{"greedy", "random"} {
		ids[name], _ = s.Player(ctx, name, "bot")
	}
	tid, _ := s.StartTournament(ctx, game.DefaultRules(), "")
	_, _, err = arena.Tournament(10, game.DefaultRules(), arena.Greedy{}, arena.NewRandom(1), func(rec arena.Record) error {
		_, err := s.SaveGame(ctx, tid, [2]int64{ids[rec.Seats[0]], ids[rec.Seats[1]]}, rec)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := s.Record(ctx, "greedy")
	if err != nil || !strings.HasPrefix(rec, "10 games: ") {
		t.Errorf("record %q, %v", rec, err)
	}

	lr := lobby.Result{Choices: []lobby.Choice{
		{Name: "greedy", Asked: "player", Given: lobby.Player, Reason: "I like to win", Attempts: 1},
		{Name: "random", Asked: "dealer", Given: lobby.Player, Reason: "?", Attempts: 2, Drafted: true},
	}}
	if err := s.SaveLobby(ctx, tid, ids, lr); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM lobby_choices WHERE drafted = 1`).Scan(&n)
	if n != 1 {
		t.Errorf("%d drafted rows, want 1", n)
	}
}

// explainer is greedy with an AI-style account of each move.
type explainer struct{ arena.Greedy }

func (explainer) Name() string { return "explainer" }
func (explainer) Explain() *arena.Explanation {
	return &arena.Explanation{Model: "test-model", Reason: "take the most cards",
		Attempts: []arena.Attempt{{Reply: `{"move":"m9"}`, Problem: "not offered", Ms: 12}, {Reply: `{"move":"m1"}`, Ms: 8}}}
}

func TestDecisionsRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "arena.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rec := arena.Match(7, game.DefaultRules(), [2]arena.Player{explainer{}, arena.NewRandom(1)})
	ids := [2]int64{}
	for i, name := range rec.Seats {
		if ids[i], err = s.Player(ctx, name, "bot"); err != nil {
			t.Fatal(err)
		}
	}
	tid, err := s.StartTournament(ctx, game.DefaultRules(), "decisions")
	if err != nil {
		t.Fatal(err)
	}
	gid, err := s.SaveGame(ctx, tid, ids, rec)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Decisions(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(rec.Decisions) {
		t.Fatalf("loaded %d decisions, saved %d", len(got), len(rec.Decisions))
	}
	// reflect.DeepEqual compares nested slices and pointers by value.
	if !reflect.DeepEqual(got, rec.Decisions) {
		t.Errorf("first decision loaded as %+v, saved as %+v", got[0], rec.Decisions[0])
	}
}

func TestReplayLoadsAndVerifies(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "arena.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rules := game.DefaultRules()
	rec := arena.Match(11, rules, [2]arena.Player{explainer{}, arena.NewRandom(4)})
	ids := map[string]int64{}
	for _, name := range rec.Seats {
		if ids[name], err = s.Player(ctx, name, "bot"); err != nil {
			t.Fatal(err)
		}
	}
	tid, err := s.StartTournament(ctx, rules, "replay test")
	if err != nil {
		t.Fatal(err)
	}
	lob := lobby.Result{Choices: []lobby.Choice{{Name: "explainer", Asked: "player", Given: lobby.Player, Reason: "ready", Attempts: 2,
		Tries: []lobby.Try{{Asked: "dealer", Reason: "?", Problem: "not a role"}, {Asked: "player", Reason: "ready"}}}}}
	if err := s.SaveLobby(ctx, tid, ids, lob); err != nil {
		t.Fatal(err)
	}
	gid, err := s.SaveGame(ctx, tid, [2]int64{ids[rec.Seats[0]], ids[rec.Seats[1]]}, rec)
	if err != nil {
		t.Fatal(err)
	}
	if latest, err := s.LatestTournament(ctx); err != nil || latest != tid {
		t.Errorf("latest tournament %d (err %v), want %d", latest, err, tid)
	}
	r, err := s.LoadReplay(ctx, gid)
	if err != nil {
		t.Fatal(err)
	}
	if r.Seats != rec.Seats || r.Result != rec.Result || len(r.Lobby) != 1 || r.Lobby[0].Reason != "ready" {
		t.Errorf("replay %+v", r)
	}
	if !reflect.DeepEqual(r.Lobby[0].Tries, lob.Choices[0].Tries) {
		t.Errorf("lobby tries loaded as %+v", r.Lobby[0].Tries)
	}
	// The saved game, read back, must replay to exactly the same result.
	if err := arena.Verify(r.Rules, r.Record()); err != nil {
		t.Error(err)
	}
	if _, err := s.LoadReplay(ctx, gid+100); err == nil {
		t.Error("a missing game should be an error")
	}

	// The whole scene: the lobby once, then the game without it.
	m, err := s.LoadMatch(ctx, tid)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Lobby) != 1 || len(m.Games) != 1 || m.Games[0].Lobby != nil || m.Games[0].GameID != gid {
		t.Errorf("match %+v", m)
	}
	if _, err := s.LoadMatch(ctx, tid+100); err == nil {
		t.Error("a missing tournament should be an error")
	}
}

func TestCommentaryRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "arena.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rec := arena.Match(2, game.DefaultRules(), [2]arena.Player{arena.Greedy{}, arena.NewRandom(1)})
	ids := [2]int64{}
	for i, name := range rec.Seats {
		if ids[i], err = s.Player(ctx, name, "bot"); err != nil {
			t.Fatal(err)
		}
	}
	tid, _ := s.StartTournament(ctx, game.DefaultRules(), "")
	gid, err := s.SaveGame(ctx, tid, ids, rec)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.LatestCommentary(ctx, gid); ok || err != nil {
		t.Fatalf("no commentary yet, got ok=%v err=%v", ok, err)
	}
	want := commentary.Commentary{Commentator: "neighbor", Model: "test",
		Calls:      []arena.Attempt{{Reply: `{"lines":[]}`, Ms: 900}},
		JudgeModel: "judge", JudgeCalls: []arena.Attempt{{Reply: `{"verdicts":[]}`, Ms: 400}},
		Results: []commentary.Result{
			{Line: commentary.Line{Beat: "b1", En: "Steady.", Ko: "차분하네요."}, EventSeq: 4, Facts: []string{"f"}, Status: commentary.OK},
			{Line: commentary.Line{Beat: "b2"}, EventSeq: 9, Facts: []string{"g"}, Status: commentary.Dropped, Problems: []string{"no line was written"}},
		}}
	if _, err := s.SaveCommentary(ctx, gid, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.LatestCommentary(ctx, gid)
	if err != nil || !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("loaded %+v (ok %v, err %v), saved %+v", got, ok, err, want)
	}
}

func TestPredictionsRoundTripAndReplace(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "arena.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rec := arena.Match(4, game.DefaultRules(), [2]arena.Player{arena.Greedy{}, arena.NewRandom(1)})
	ids := [2]int64{}
	for i, name := range rec.Seats {
		ids[i], _ = s.Player(ctx, name, "bot")
	}
	tid, _ := s.StartTournament(ctx, game.DefaultRules(), "")
	gid, err := s.SaveGame(ctx, tid, ids, rec)
	if err != nil {
		t.Fatal(err)
	}
	first := []spectate.Prediction{
		{Spectator: "professor", EventSeq: 0, Winner: "greedy", Confidence: 0.7, Reason: "better odds",
			Tries: []arena.Attempt{{Reply: `{"winner":"greedy"}`, Ms: 5}}},
		{Spectator: "rookie", EventSeq: 0, Tries: []arena.Attempt{{Reply: "?", Problem: "that was not valid JSON"}}},
	}
	if err := s.SavePredictions(ctx, gid, "test", first); err != nil {
		t.Fatal(err)
	}
	got, err := s.Predictions(ctx, gid)
	if err != nil || !reflect.DeepEqual(got, first) {
		t.Errorf("loaded %+v (err %v)", got, err)
	}
	// A new run replaces the old one.
	if err := s.SavePredictions(ctx, gid, "test", first[:1]); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Predictions(ctx, gid); len(got) != 1 {
		t.Errorf("after replacing: %d predictions", len(got))
	}
}

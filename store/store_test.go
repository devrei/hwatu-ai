package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"hwatu-ai/arena"
	"hwatu-ai/game"
	"hwatu-ai/lobby"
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

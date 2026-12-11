package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/commentary"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/lobby"
	"github.com/devrei/hwatu-ai/engine/spectate"
)

// Replay is one saved game with everything needed to show it and to check it:
// the lobby before it, every event, and every decision in the AI's own words.
type Replay struct {
	Format     string           `json:"format"` // "hwatu-replay/1"
	GameID     int64            `json:"gameId"`
	Tournament int64            `json:"tournament"`
	Note       string           `json:"note"`
	Recorded   string           `json:"recorded"` // when the tournament started, UTC
	Rules      game.Rules       `json:"rules"`
	Seed       uint64           `json:"seed"`
	Seats      [2]string        `json:"seats"`
	Result     game.Result      `json:"result"`
	Illegal    [2]int           `json:"illegal"`
	Lobby      []lobby.Choice   `json:"lobby,omitempty"`
	Events     []game.Event     `json:"events"`
	Decisions  []arena.Decision `json:"decisions"`
	Frames     []arena.Frame    `json:"frames"` // the board before the first move and after each one; cmd/replay adds them

	Commentary  *commentary.Commentary `json:"commentary,omitempty"` // the newest run, if any
	Predictions []spectate.Prediction  `json:"predictions,omitempty"`
}

// Record turns a replay back into the arena's form, for arena.Verify.
func (r Replay) Record() arena.Record {
	return arena.Record{Seed: r.Seed, Seats: r.Seats, Result: r.Result, Illegal: r.Illegal,
		Events: r.Events, Decisions: r.Decisions}
}

// GameSummary is one line in a list of saved games.
type GameSummary struct {
	ID     int64
	Seed   uint64
	Seats  [2]string
	Winner int
	Points int
}

// LatestTournament returns the newest tournament's ID, or 0 if there is none.
func (s *Store) LatestTournament(ctx context.Context) (int64, error) {
	var id sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM tournaments`).Scan(&id)
	return id.Int64, err
}

// Games lists a tournament's games in the order they were played.
func (s *Store) Games(ctx context.Context, tournamentID int64) ([]GameSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT g.id, g.seed, p0.name, p1.name, g.winner_seat, g.points
		FROM games g JOIN players p0 ON p0.id = g.seat0 JOIN players p1 ON p1.id = g.seat1
		WHERE g.tournament_id = ? ORDER BY g.id`, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GameSummary
	for rows.Next() {
		var g GameSummary
		var seed int64
		if err := rows.Scan(&g.ID, &seed, &g.Seats[0], &g.Seats[1], &g.Winner, &g.Points); err != nil {
			return nil, err
		}
		g.Seed = uint64(seed)
		out = append(out, g)
	}
	return out, rows.Err()
}

// LoadReplay reads one game and its tournament's lobby back from the database.
func (s *Store) LoadReplay(ctx context.Context, gameID int64) (Replay, error) {
	r := Replay{Format: "hwatu-replay/1", GameID: gameID}
	var seed int64
	var rules string
	err := s.db.QueryRowContext(ctx, `SELECT g.tournament_id, t.note, t.started, t.rules, g.seed,
			p0.name, p1.name, g.winner_seat, g.points, g.base, g.gos, g.pi_bak, g.gwang_bak, g.go_bak,
			g.illegal0, g.illegal1
		FROM games g JOIN tournaments t ON t.id = g.tournament_id
			JOIN players p0 ON p0.id = g.seat0 JOIN players p1 ON p1.id = g.seat1
		WHERE g.id = ?`, gameID).Scan(&r.Tournament, &r.Note, &r.Recorded, &rules, &seed,
		&r.Seats[0], &r.Seats[1], &r.Result.Winner, &r.Result.Points, &r.Result.Base, &r.Result.Gos,
		&r.Result.PiBak, &r.Result.GwangBak, &r.Result.GoBak, &r.Illegal[0], &r.Illegal[1])
	if err == sql.ErrNoRows {
		return r, fmt.Errorf("no game %d", gameID)
	} else if err != nil {
		return r, err
	}
	r.Seed = uint64(seed)
	if err := json.Unmarshal([]byte(rules), &r.Rules); err != nil {
		return r, err
	}
	if r.Lobby, err = s.lobbyChoices(ctx, r.Tournament); err != nil {
		return r, err
	}
	if r.Events, err = s.events(ctx, gameID); err != nil {
		return r, err
	}
	if r.Decisions, err = s.Decisions(ctx, gameID); err != nil {
		return r, err
	}
	c, ok, err := s.LatestCommentary(ctx, gameID)
	if err != nil {
		return r, err
	}
	if ok {
		r.Commentary = &c
	}
	r.Predictions, err = s.Predictions(ctx, gameID)
	return r, err
}

func (s *Store) events(ctx context.Context, gameID int64) ([]game.Event, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT turn, seat, kind, cards, score FROM events WHERE game_id = ? ORDER BY seq`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []game.Event
	for rows.Next() {
		var e game.Event
		var cards string
		if err := rows.Scan(&e.Turn, &e.Player, &e.Kind, &cards, &e.Score); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(cards), &e.Cards); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) lobbyChoices(ctx context.Context, tournamentID int64) ([]lobby.Choice, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.name, l.asked, l.given, l.reason, l.attempts, l.drafted, l.tries
		FROM lobby_choices l JOIN players p ON p.id = l.player_id
		WHERE l.tournament_id = ? ORDER BY l.seq`, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []lobby.Choice
	for rows.Next() {
		var c lobby.Choice
		var tries sql.NullString // NULL for lobbies saved before tries were kept
		if err := rows.Scan(&c.Name, &c.Asked, &c.Given, &c.Reason, &c.Attempts, &c.Drafted, &tries); err != nil {
			return nil, err
		}
		if tries.Valid {
			if err := json.Unmarshal([]byte(tries.String), &c.Tries); err != nil {
				return nil, err
			}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Match is a whole scene: the lobby once, then every game of the tournament.
type Match struct {
	Format     string         `json:"format"` // "hwatu-match/1"
	Tournament int64          `json:"tournament"`
	Note       string         `json:"note"`
	Recorded   string         `json:"recorded"`
	Rules      game.Rules     `json:"rules"`
	Lobby      []lobby.Choice `json:"lobby,omitempty"`
	Games      []Replay       `json:"games"` // each without the lobby, which is above
}

// LoadMatch reads a tournament's lobby and all its games, in play order.
func (s *Store) LoadMatch(ctx context.Context, tournamentID int64) (Match, error) {
	m := Match{Format: "hwatu-match/1", Tournament: tournamentID}
	var rules string
	err := s.db.QueryRowContext(ctx, `SELECT note, started, rules FROM tournaments WHERE id = ?`, tournamentID).
		Scan(&m.Note, &m.Recorded, &rules)
	if err == sql.ErrNoRows {
		return m, fmt.Errorf("no tournament %d", tournamentID)
	} else if err != nil {
		return m, err
	}
	if err := json.Unmarshal([]byte(rules), &m.Rules); err != nil {
		return m, err
	}
	if m.Lobby, err = s.lobbyChoices(ctx, tournamentID); err != nil {
		return m, err
	}
	games, err := s.Games(ctx, tournamentID)
	if err != nil {
		return m, err
	}
	for _, g := range games {
		r, err := s.LoadReplay(ctx, g.ID)
		if err != nil {
			return m, err
		}
		r.Lobby = nil
		m.Games = append(m.Games, r)
	}
	return m, nil
}

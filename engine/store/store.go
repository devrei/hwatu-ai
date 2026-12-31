// Package store saves tournaments, games and their event logs in SQLite.
// The whole database is one file; nothing needs to run besides this program.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/devrei/hwatu-ai/engine/arena"
	"github.com/devrei/hwatu-ai/engine/game"
	"github.com/devrei/hwatu-ai/engine/lobby"

	_ "modernc.org/sqlite" // registers the "sqlite" driver; the blank name means "import for side effects only"
)

// migrations[i] upgrades the schema from version i to i+1. Add new steps at
// the end; never edit one that has already run on someone's database.
var migrations = []string{`
CREATE TABLE players (
	id      INTEGER PRIMARY KEY,
	name    TEXT NOT NULL UNIQUE,
	kind    TEXT NOT NULL CHECK (kind IN ('bot', 'agent')),
	created TEXT NOT NULL
);
CREATE TABLE tournaments (
	id       INTEGER PRIMARY KEY,
	rules    TEXT NOT NULL,
	note     TEXT NOT NULL DEFAULT '',
	started  TEXT NOT NULL,
	finished TEXT
);
CREATE TABLE games (
	id            INTEGER PRIMARY KEY,
	tournament_id INTEGER NOT NULL REFERENCES tournaments(id),
	seed          INTEGER NOT NULL,
	seat0         INTEGER NOT NULL REFERENCES players(id),
	seat1         INTEGER NOT NULL REFERENCES players(id),
	winner_seat   INTEGER NOT NULL CHECK (winner_seat IN (-1, 0, 1)),
	points        INTEGER NOT NULL,
	base          INTEGER NOT NULL,
	gos           INTEGER NOT NULL,
	pi_bak        INTEGER NOT NULL,
	gwang_bak     INTEGER NOT NULL,
	go_bak        INTEGER NOT NULL,
	illegal0      INTEGER NOT NULL,
	illegal1      INTEGER NOT NULL
);
CREATE INDEX games_tournament ON games(tournament_id);
CREATE TABLE events (
	game_id INTEGER NOT NULL REFERENCES games(id),
	seq     INTEGER NOT NULL,
	turn    INTEGER NOT NULL,
	seat    INTEGER NOT NULL,
	kind    TEXT NOT NULL,
	cards   TEXT NOT NULL,
	score   INTEGER NOT NULL,
	PRIMARY KEY (game_id, seq)
);
`, `
CREATE TABLE lobby_choices (
	tournament_id INTEGER NOT NULL REFERENCES tournaments(id),
	seq           INTEGER NOT NULL, -- order in which agents were asked
	player_id     INTEGER NOT NULL REFERENCES players(id),
	asked         TEXT NOT NULL,    -- the agent's raw answer, may be invalid
	given         TEXT NOT NULL CHECK (given IN ('player', 'commentator', 'spectator')),
	reason        TEXT NOT NULL,
	attempts      INTEGER NOT NULL,
	drafted       INTEGER NOT NULL,
	PRIMARY KEY (tournament_id, seq)
);
`, `
CREATE TABLE decisions (
	game_id   INTEGER NOT NULL REFERENCES games(id),
	seq       INTEGER NOT NULL, -- order of the decision in the game
	seat      INTEGER NOT NULL CHECK (seat IN (0, 1)),
	event_seq INTEGER NOT NULL, -- first event this move caused
	options   TEXT NOT NULL,    -- JSON: the legal moves offered
	chosen    TEXT NOT NULL,    -- JSON: the move the player answered
	legal     INTEGER NOT NULL,
	model     TEXT,             -- NULL for bots
	reason    TEXT,
	attempts  TEXT,             -- JSON: every raw reply, rejection reason and time
	PRIMARY KEY (game_id, seq)
);
`, `
-- Every lobby answer in order, rejected ones included (JSON). NULL for
-- lobbies saved before this column existed.
ALTER TABLE lobby_choices ADD COLUMN tries TEXT;
`, `
-- One commentator's run over one game: the raw model replies are kept.
CREATE TABLE commentary_runs (
	id          INTEGER PRIMARY KEY,
	game_id     INTEGER NOT NULL REFERENCES games(id),
	commentator TEXT NOT NULL,
	model       TEXT NOT NULL,
	created     TEXT NOT NULL,
	calls       TEXT NOT NULL -- JSON: every raw reply and its timing
);
CREATE TABLE commentary (
	run_id    INTEGER NOT NULL REFERENCES commentary_runs(id),
	seq       INTEGER NOT NULL,
	beat      TEXT NOT NULL,
	event_seq INTEGER NOT NULL, -- shown when the replay reaches this event
	en        TEXT NOT NULL,
	ko        TEXT NOT NULL,
	status    TEXT NOT NULL CHECK (status IN ('ok', 'rewritten', 'dropped')),
	facts     TEXT NOT NULL, -- JSON: what the line was checked against
	problems  TEXT,          -- JSON: why it was rewritten or dropped
	PRIMARY KEY (run_id, seq)
);
`, `
-- The judge that read each line against its facts; NULL when none was used.
ALTER TABLE commentary_runs ADD COLUMN judge_model TEXT;
ALTER TABLE commentary_runs ADD COLUMN judge_calls TEXT;
`, `
-- Spectators' forecasts of the winner, before the game and after each go.
CREATE TABLE predictions (
	game_id    INTEGER NOT NULL REFERENCES games(id),
	spectator  TEXT NOT NULL,
	model      TEXT NOT NULL,
	event_seq  INTEGER NOT NULL, -- 0 is before the game
	winner     TEXT,             -- NULL if no valid answer was given
	confidence REAL,
	reason     TEXT,
	tries      TEXT NOT NULL,    -- JSON: every raw reply
	PRIMARY KEY (game_id, spectator, event_seq)
);
`}

// Store wraps the database connection.
type Store struct{ db *sql.DB }

// Open opens (or creates) the database file and brings its schema up to date.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	s := &Store{db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	for ; version < len(migrations); version++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[version]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", version+1, err)
		}
		// PRAGMA cannot take a ? parameter; version is our own integer, not user input.
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// Player returns the ID for a player name, creating the player if needed.
// ctx (context) is passed through every database call so a caller can cancel
// slow work; it is Go's convention for anything that waits on I/O.
func (s *Store) Player(ctx context.Context, name, kind string) (int64, error) {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO players (name, kind, created) VALUES (?, ?, ?) ON CONFLICT(name) DO NOTHING`,
		name, kind, now())
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM players WHERE name = ?`, name).Scan(&id)
	return id, err
}

// StartTournament records a new tournament and returns its ID.
func (s *Store) StartTournament(ctx context.Context, rules game.Rules, note string) (int64, error) {
	rulesJSON, err := json.Marshal(rules)
	if err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO tournaments (rules, note, started) VALUES (?, ?, ?)`, string(rulesJSON), note, now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// FinishTournament marks a tournament as complete.
func (s *Store) FinishTournament(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tournaments SET finished = ? WHERE id = ?`, now(), id)
	return err
}

// SaveGame stores one game and its whole event log in a single transaction,
// so a crash never leaves half a game behind.
func (s *Store) SaveGame(ctx context.Context, tournamentID int64, seats [2]int64, rec arena.Record) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // does nothing once Commit has succeeded

	r := rec.Result
	res, err := tx.ExecContext(ctx, `INSERT INTO games
		(tournament_id, seed, seat0, seat1, winner_seat, points, base, gos, pi_bak, gwang_bak, go_bak, illegal0, illegal1)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tournamentID, int64(rec.Seed), seats[0], seats[1], r.Winner, r.Points, r.Base, r.Gos,
		r.PiBak, r.GwangBak, r.GoBak, rec.Illegal[0], rec.Illegal[1])
	if err != nil {
		return 0, err
	}
	gameID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO events (game_id, seq, turn, seat, kind, cards, score) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	for i, e := range rec.Events {
		cards, err := json.Marshal(e.Cards)
		if err != nil {
			return 0, err
		}
		if _, err := stmt.ExecContext(ctx, gameID, i, e.Turn, e.Player, string(e.Kind), string(cards), e.Score); err != nil {
			return 0, err
		}
	}
	if err := saveDecisions(ctx, tx, gameID, rec.Decisions); err != nil {
		return 0, err
	}
	return gameID, tx.Commit()
}

func saveDecisions(ctx context.Context, tx *sql.Tx, gameID int64, ds []arena.Decision) error {
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO decisions
		(game_id, seq, seat, event_seq, options, chosen, legal, model, reason, attempts)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, d := range ds {
		options, err := json.Marshal(d.Options)
		if err != nil {
			return err
		}
		chosen, err := json.Marshal(d.Chosen)
		if err != nil {
			return err
		}
		// A nil value is saved as SQL NULL: bots leave these columns empty.
		var model, reason, attempts any
		if d.Why != nil {
			b, err := json.Marshal(d.Why.Attempts)
			if err != nil {
				return err
			}
			model, reason, attempts = d.Why.Model, d.Why.Reason, string(b)
		}
		if _, err := stmt.ExecContext(ctx, gameID, i, d.Seat, d.EventSeq, string(options), string(chosen),
			d.Legal, model, reason, attempts); err != nil {
			return err
		}
	}
	return nil
}

// Decisions loads every decision of a game, in order, as SaveGame stored them.
func (s *Store) Decisions(ctx context.Context, gameID int64) ([]arena.Decision, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT seat, event_seq, options, chosen, legal, model, reason, attempts
		FROM decisions WHERE game_id = ? ORDER BY seq`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []arena.Decision
	for rows.Next() {
		var d arena.Decision
		var options, chosen string
		// sql.NullString can hold SQL NULL, which a plain string cannot.
		var model, reason, attempts sql.NullString
		if err := rows.Scan(&d.Seat, &d.EventSeq, &options, &chosen, &d.Legal, &model, &reason, &attempts); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(options), &d.Options); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(chosen), &d.Chosen); err != nil {
			return nil, err
		}
		if model.Valid {
			d.Why = &arena.Explanation{Model: model.String, Reason: reason.String}
			if err := json.Unmarshal([]byte(attempts.String), &d.Why.Attempts); err != nil {
				return nil, err
			}
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Standings totals every player's record in one tournament, straight from the
// saved games. It should always agree with the arena's own Stats.
//
// How the SQL works: each game row has two players (seat0 and seat1). The WITH
// part turns every game into two rows, one per seat, so each player can be
// grouped and counted the same way. (winner_seat = seat) is 1 when true and
// 0 when false in SQLite, so SUM of it counts wins. ?1 is the tournament ID,
// passed separately so it can never be mistaken for SQL code (no SQL injection).
func (s *Store) Standings(ctx context.Context, tournamentID int64) ([]arena.Stats, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH seats AS (
			SELECT seat0 AS player, 0 AS seat, winner_seat, points, illegal0 AS illegal FROM games WHERE tournament_id = ?1
			UNION ALL
			SELECT seat1, 1, winner_seat, points, illegal1 FROM games WHERE tournament_id = ?1
		)
		SELECT p.name,
			COUNT(*),
			SUM(winner_seat = seat),
			SUM(winner_seat = 1 - seat),
			SUM(winner_seat = -1),
			SUM(CASE WHEN winner_seat = seat THEN points ELSE 0 END),
			SUM(CASE WHEN winner_seat = 1 - seat THEN points ELSE 0 END),
			SUM(illegal)
		FROM seats JOIN players p ON p.id = seats.player
		GROUP BY p.id
		ORDER BY SUM(CASE WHEN winner_seat = seat THEN points WHEN winner_seat = 1 - seat THEN -points ELSE 0 END) DESC`,
		tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []arena.Stats
	// rows.Next moves to the next result row; Scan copies its columns into
	// the fields, in the same order as the SELECT.
	for rows.Next() {
		var st arena.Stats
		if err := rows.Scan(&st.Name, &st.Games, &st.Wins, &st.Losses, &st.Nagari,
			&st.PointsWon, &st.PointsLost, &st.Illegal); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// EventCount returns how many events were saved for a game.
func (s *Store) EventCount(ctx context.Context, gameID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE game_id = ?`, gameID).Scan(&n)
	return n, err
}

// SaveLobby stores every agent's role choice for a tournament.
// playerIDs maps agent names to their IDs in the players table.
func (s *Store) SaveLobby(ctx context.Context, tournamentID int64, playerIDs map[string]int64, r lobby.Result) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, c := range r.Choices {
		tries, err := json.Marshal(c.Tries)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO lobby_choices
			(tournament_id, seq, player_id, asked, given, reason, attempts, drafted, tries)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			tournamentID, i, playerIDs[c.Name], c.Asked, string(c.Given), c.Reason, c.Attempts, c.Drafted, string(tries)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Record summarises a player's results across all tournaments, in words an
// agent can read, e.g. "12 games: 7 wins, 4 losses, 1 nagari". It returns
// "" for a player with no games.
func (s *Store) Record(ctx context.Context, name string) (string, error) {
	var games, wins, losses int
	err := s.db.QueryRowContext(ctx, `
		WITH seats AS (
			SELECT seat0 AS player, 0 AS seat, winner_seat FROM games
			UNION ALL
			SELECT seat1, 1, winner_seat FROM games
		)
		SELECT COUNT(*), COALESCE(SUM(winner_seat = seat), 0), COALESCE(SUM(winner_seat = 1 - seat), 0)
		FROM seats JOIN players p ON p.id = seats.player
		WHERE p.name = ?`, name).Scan(&games, &wins, &losses)
	if err != nil || games == 0 {
		return "", err
	}
	return fmt.Sprintf("%d games: %d wins, %d losses, %d nagari", games, wins, losses, games-wins-losses), nil
}

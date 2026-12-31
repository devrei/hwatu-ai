package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/devrei/hwatu-ai/engine/spectate"
)

// SavePredictions replaces a game's predictions with a new set.
func (s *Store) SavePredictions(ctx context.Context, gameID int64, model string, ps []spectate.Prediction) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM predictions WHERE game_id = ?`, gameID); err != nil {
		return err
	}
	for _, p := range ps {
		tries, err := json.Marshal(p.Tries)
		if err != nil {
			return err
		}
		var winner, confidence, reason any // NULL when no valid answer was given
		if p.Winner != "" {
			winner, confidence, reason = p.Winner, p.Confidence, p.Reason
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO predictions
			(game_id, spectator, model, event_seq, winner, confidence, reason, tries) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			gameID, p.Spectator, model, p.EventSeq, winner, confidence, reason, string(tries)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Predictions loads a game's predictions in game order, then by spectator.
func (s *Store) Predictions(ctx context.Context, gameID int64) ([]spectate.Prediction, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT spectator, event_seq, winner, confidence, reason, tries
		FROM predictions WHERE game_id = ? ORDER BY event_seq, spectator`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []spectate.Prediction
	for rows.Next() {
		var p spectate.Prediction
		var winner, reason sql.NullString
		var confidence sql.NullFloat64
		var tries string
		if err := rows.Scan(&p.Spectator, &p.EventSeq, &winner, &confidence, &reason, &tries); err != nil {
			return nil, err
		}
		p.Winner, p.Confidence, p.Reason = winner.String, confidence.Float64, reason.String
		if err := json.Unmarshal([]byte(tries), &p.Tries); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

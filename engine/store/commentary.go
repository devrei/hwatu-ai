package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/devrei/hwatu-ai/engine/commentary"
)

// SaveCommentary stores one commentator's run over a game, every line
// included, dropped ones too, so the fact check can be audited later.
func (s *Store) SaveCommentary(ctx context.Context, gameID int64, c commentary.Commentary) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	calls, err := json.Marshal(c.Calls)
	if err != nil {
		return 0, err
	}
	var judgeModel, judgeCalls any // NULL when no judge was used
	if c.JudgeModel != "" {
		b, err := json.Marshal(c.JudgeCalls)
		if err != nil {
			return 0, err
		}
		judgeModel, judgeCalls = c.JudgeModel, string(b)
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO commentary_runs (game_id, commentator, model, created, calls, judge_model, judge_calls)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, gameID, c.Commentator, c.Model, now(), string(calls), judgeModel, judgeCalls)
	if err != nil {
		return 0, err
	}
	runID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, r := range c.Results {
		facts, err := json.Marshal(r.Facts)
		if err != nil {
			return 0, err
		}
		var problems any // NULL when there were none
		if len(r.Problems) > 0 {
			b, err := json.Marshal(r.Problems)
			if err != nil {
				return 0, err
			}
			problems = string(b)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO commentary
			(run_id, seq, beat, event_seq, en, ko, status, facts, problems) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			runID, i, r.Beat, r.EventSeq, r.En, r.Ko, string(r.Status), string(facts), problems); err != nil {
			return 0, err
		}
	}
	return runID, tx.Commit()
}

// LatestCommentary loads the newest commentary run for a game; ok is false if there is none.
func (s *Store) LatestCommentary(ctx context.Context, gameID int64) (c commentary.Commentary, ok bool, err error) {
	var runID int64
	var calls string
	var judgeModel, judgeCalls sql.NullString
	err = s.db.QueryRowContext(ctx, `SELECT id, commentator, model, calls, judge_model, judge_calls FROM commentary_runs
		WHERE game_id = ? ORDER BY id DESC LIMIT 1`, gameID).Scan(&runID, &c.Commentator, &c.Model, &calls, &judgeModel, &judgeCalls)
	if err == sql.ErrNoRows {
		return c, false, nil
	} else if err != nil {
		return c, false, err
	}
	if err := json.Unmarshal([]byte(calls), &c.Calls); err != nil {
		return c, false, err
	}
	if judgeModel.Valid {
		c.JudgeModel = judgeModel.String
		if err := json.Unmarshal([]byte(judgeCalls.String), &c.JudgeCalls); err != nil {
			return c, false, err
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT beat, event_seq, en, ko, status, facts, problems
		FROM commentary WHERE run_id = ? ORDER BY seq`, runID)
	if err != nil {
		return c, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var r commentary.Result
		var facts string
		var problems sql.NullString
		if err := rows.Scan(&r.Beat, &r.EventSeq, &r.En, &r.Ko, &r.Status, &facts, &problems); err != nil {
			return c, false, err
		}
		if err := json.Unmarshal([]byte(facts), &r.Facts); err != nil {
			return c, false, err
		}
		if problems.Valid {
			if err := json.Unmarshal([]byte(problems.String), &r.Problems); err != nil {
				return c, false, err
			}
		}
		c.Results = append(c.Results, r)
	}
	return c, true, rows.Err()
}

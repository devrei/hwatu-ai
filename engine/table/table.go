// Package table runs one game between an outside player, who moves one call
// at a time, and a bot that answers at once. The arena drives both players
// in a loop; here the loop is turned inside out so something outside this
// program, such as a model connected over MCP, can play at its own pace.
package table

import (
	"errors"
	"slices"
	"sync"

	"hwatu-ai/arena"
	"hwatu-ai/game"
)

// Table is one game in progress. A mutex guards it, because an MCP server
// may receive calls at the same time.
type Table struct {
	mu   sync.Mutex
	g    *game.Game
	bot  arena.Player
	seat int // the outside player's seat; 0 moves first
	Seed uint64
}

// ErrGameOver is returned for a move after the game has ended.
var ErrGameOver = errors.New("the game is over")

// New deals a game and lets the bot move first if the outside player sits
// in seat 1, so the table always waits on the outside player.
func New(seed uint64, rules game.Rules, bot arena.Player, seat int) *Table {
	t := &Table{g: game.New(seed, rules), bot: bot, seat: seat, Seed: seed}
	t.botMoves()
	return t
}

// Turn returns what the outside player sees and the moves they may make.
// The moves are empty once the game is over.
func (t *Table) Turn() (game.View, []game.Move) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.g.Phase() == game.Over {
		return t.g.ViewFor(t.seat), nil
	}
	return t.g.ViewFor(t.seat), t.g.LegalMoves()
}

// Result says whether the game is over and, if so, how it ended. Winner is
// "you", the bot's name, or "" for nagari (nobody won).
func (t *Table) Result() (over bool, winner string, r game.Result) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.g.Phase() != game.Over {
		return false, "", game.Result{}
	}
	r = t.g.Result()
	switch r.Winner {
	case t.seat:
		winner = "you"
	case 1 - t.seat:
		winner = t.bot.Name()
	}
	return true, winner, r
}

// Play makes the outside player's move, then lets the bot move until it is
// the outside player's turn again or the game is over. It returns every
// event since the move, the bot's included, in order.
func (t *Table) Play(m game.Move) ([]game.Event, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.g.Phase() == game.Over {
		return nil, ErrGameOver
	}
	from := t.g.EventCount()
	if err := t.g.Apply(m); err != nil {
		return nil, err
	}
	t.botMoves()
	return t.g.Events()[from:], nil
}

// Seat is the outside player's seat: 0 or 1.
func (t *Table) Seat() int { return t.seat }

// botMoves plays the bot's turns. A bot that answers with a move it was not
// offered gets the first legal one instead, as in the arena.
func (t *Table) botMoves() {
	for t.g.Phase() != game.Over && t.g.Turn() != t.seat {
		legal := t.g.LegalMoves()
		m := t.bot.Choose(t.g.ViewFor(t.g.Turn()), legal)
		if !slices.Contains(legal, m) {
			m = legal[0]
		}
		if err := t.g.Apply(m); err != nil {
			panic(err) // a legal move was refused: a bug in the engine
		}
	}
}

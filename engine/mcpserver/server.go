// Package mcpserver offers Hwatu over MCP (the Model Context Protocol), so
// any MCP client, such as Claude Code or Claude Desktop, can deal a game
// against a bot and play it.
//
// The information tools are the very ones our own agents get through Ollama
// function calling: the same descriptions (agents.GameTools) and the same
// code (agents.RunTool). Function calling hands tools to our own agent; MCP
// publishes them in a standard form for any client to use.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"hwatu-ai/agents"
	"hwatu-ai/arena"
	"hwatu-ai/game"
	"hwatu-ai/table"
)

// Instructions are sent to the client when it connects.
const Instructions = `Play Matgo (two-player Go-Stop with Korean hwatu cards) against a simple bot.
Call new_game to deal, then my_turn to see your cards and the legal moves (m1, m2, ...).
unseen_cards, score_if and pile_breakdown help you decide; play_move makes your move,
after which the bot answers at once. The tools only ever show what a real player at the
table could see.`

// Saver keeps a finished game, for example in the arena database, and
// returns its id. The record has already passed arena.Verify.
type Saver func(ctx context.Context, rules game.Rules, rec arena.Record) (int64, error)

// Server holds the one game in progress.
type Server struct {
	mu      sync.Mutex
	table   *table.Table
	bot     arena.Player
	save    Saver              // nil: games are not kept
	pending *arena.Explanation // lookups since the last move, for the next one
	since   time.Time          // when the player's current turn began
}

// New returns an MCP server whose games are played against bot. Each
// finished game is passed to save, unless save is nil.
func New(bot arena.Player, save Saver) *mcp.Server {
	s := &Server{bot: bot, save: save}
	srv := mcp.NewServer(&mcp.Implementation{Name: "hwatu", Title: "Hwatu Arena", Version: "0.1.0"},
		&mcp.ServerOptions{Instructions: Instructions})

	srv.AddTool(&mcp.Tool{
		Name:        "new_game",
		Description: "Deal a new game against the bot, replacing any game in progress. Returns the rules and your first turn.",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"seed":     map[string]any{"type": "integer", "minimum": 0, "description": "deal number; the same seed deals the same cards. Leave out for a random deal."},
			"go_first": map[string]any{"type": "boolean", "description": "true (the default) to move first"},
			"player":   map[string]any{"type": "string", "description": "your name for the game record, ideally your model, e.g. \"Claude Opus 5.5\""},
		}},
	}, s.newGame)
	srv.AddTool(&mcp.Tool{
		Name:        "my_turn",
		Description: "Your hand, the table, both captured piles, the scores and your legal moves; or the result once the game is over.",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, s.myTurn)

	// The same tools, and the same code, as our own agents use.
	for _, t := range agents.GameTools {
		tool := &mcp.Tool{Name: t.Function.Name, Description: t.Function.Description, InputSchema: t.Function.Parameters}
		if t.Function.Name == agents.PlayMove {
			srv.AddTool(tool, s.playMove)
			continue
		}
		tool.Annotations = &mcp.ToolAnnotations{ReadOnlyHint: true}
		srv.AddTool(tool, s.lookUp)
	}
	return srv
}

func text(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

// refuse is a tool error: shown to the model so it can try again, not a
// protocol failure.
func refuse(format string, args ...any) *mcp.CallToolResult {
	r := text(format, args...)
	r.IsError = true
	return r
}

func (s *Server) current() *table.Table {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.table
}

func (s *Server) newGame(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var in struct {
		Seed    *uint64 `json:"seed"`
		GoFirst *bool   `json:"go_first"`
		Player  string  `json:"player"`
	}
	if len(req.Params.Arguments) > 0 {
		if err := json.Unmarshal(req.Params.Arguments, &in); err != nil {
			return refuse("seed must be a whole number and go_first true or false"), nil
		}
	}
	seed := rand.Uint64N(1 << 32)
	if in.Seed != nil {
		seed = *in.Seed
	}
	seat := 0
	if in.GoFirst != nil && !*in.GoFirst {
		seat = 1
	}
	name := playerName(in.Player, req.Session)
	t := table.New(seed, game.DefaultRules(), name, s.bot, seat)
	s.mu.Lock()
	s.table, s.pending, s.since = t, nil, time.Now()
	s.mu.Unlock()
	return text("New game, seed %d, against %s.\n\n%s\n\n%s", seed, s.bot.Name(), agents.RulesSummary, s.turnText(t)), nil
}

func (s *Server) myTurn(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	t := s.current()
	if t == nil {
		return refuse("No game yet: call new_game first."), nil
	}
	return text("%s", s.turnText(t)), nil
}

// lookUp answers unseen_cards, score_if and pile_breakdown.
func (s *Server) lookUp(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	t := s.current()
	if t == nil {
		return refuse("No game yet: call new_game first."), nil
	}
	v, legal := t.Turn()
	out, err := agents.RunTool(req.Params.Name, req.Params.Arguments, v, legal)
	use := arena.ToolUse{Name: req.Params.Name, Args: req.Params.Arguments, Result: out}
	if err != nil {
		use.Error = err.Error()
	}
	s.note(arena.Attempt{Tools: []arena.ToolUse{use}})
	if err != nil {
		return refuse("%s", err), nil
	}
	return text("%s", out), nil
}

// note keeps one step of the player's thinking for the move it leads to.
// Ms is the time since the turn began, or since the step before.
func (s *Server) note(a arena.Attempt) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		s.pending = &arena.Explanation{Model: "", Attempts: []arena.Attempt{}}
	}
	now := time.Now()
	a.Ms = now.Sub(s.since).Milliseconds()
	s.since = now
	s.pending.Attempts = append(s.pending.Attempts, a)
}

// take hands over the explanation gathered for this move and starts the next.
func (s *Server) take() *arena.Explanation {
	s.mu.Lock()
	defer s.mu.Unlock()
	ex := s.pending
	s.pending, s.since = nil, time.Now()
	return ex
}

func (s *Server) playMove(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	t := s.current()
	if t == nil {
		return refuse("No game yet: call new_game first."), nil
	}
	use := arena.ToolUse{Name: agents.PlayMove, Args: req.Params.Arguments}
	var in struct{ Move, Reason string }
	if err := json.Unmarshal(req.Params.Arguments, &in); err != nil {
		use.Error = "play_move needs a move id such as m1 and a reason"
		s.note(arena.Attempt{Problem: use.Error, Tools: []arena.ToolUse{use}})
		return refuse("%s", use.Error), nil
	}
	_, legal := t.Turn()
	i := agents.MoveIndex(in.Move, len(legal))
	if i < 0 {
		use.Error = fmt.Sprintf("%q is not one of the offered moves; call my_turn to see them", in.Move)
		s.note(arena.Attempt{Problem: use.Error, Tools: []arena.ToolUse{use}})
		return refuse("%s", use.Error), nil
	}
	s.note(arena.Attempt{Tools: []arena.ToolUse{use}})
	why := s.take()
	why.Model, why.Reason = t.Name(), in.Reason
	events, err := t.Play(legal[i], why)
	if err != nil {
		return refuse("%s", err), nil
	}
	var b strings.Builder
	b.WriteString("What happened:\n")
	for _, e := range events {
		b.WriteString("  " + s.describe(t, e) + "\n")
	}
	b.WriteString("\n" + s.turnText(t))
	if rec, over := t.Record(); over && s.save != nil {
		b.WriteString("\n" + s.keep(ctx, t, rec))
	}
	return text("%s", b.String()), nil
}

// keep verifies a finished game and saves it. The outcome is told to the
// player, since a game that fails to save should not pass silently.
func (s *Server) keep(ctx context.Context, t *table.Table, rec arena.Record) string {
	if err := arena.Verify(t.Rules(), rec); err != nil {
		return "Not saved: the record failed verification: " + err.Error()
	}
	id, err := s.save(ctx, t.Rules(), rec)
	if err != nil {
		return "Not saved: " + err.Error()
	}
	return fmt.Sprintf("Saved as game %d.", id)
}

// playerName is how the outside player appears in the records. The client
// reports its program's name; the model is whatever the player says it is,
// so it is marked as self-reported.
func playerName(said string, ss *mcp.ServerSession) string {
	client := "unknown client"
	if ss != nil {
		if p := ss.InitializeParams(); p != nil && p.ClientInfo != nil {
			client = p.ClientInfo.Name
		}
	}
	said = strings.TrimSpace(said)
	if said == "" {
		said = "unnamed"
	}
	if r := []rune(said); len(r) > 40 {
		said = string(r[:40])
	}
	return fmt.Sprintf("%s (self-reported, via MCP from %s)", said, client)
}

// turnText is the current turn as the agents see it, or the result.
func (s *Server) turnText(t *table.Table) string {
	if over, winner, r := t.Result(); over {
		if winner == "" {
			return "Game over: nagari, nobody won."
		}
		return fmt.Sprintf("Game over: %s won %d points (base %d, gos %d, pi-bak %t, gwang-bak %t, go-bak %t). Call new_game to play again.",
			winner, r.Points, r.Base, r.Gos, r.PiBak, r.GwangBak, r.GoBak)
	}
	v, legal := t.Turn()
	return agents.Situation(v, legal)
}

// describe turns one game event into a line, from the outside player's side.
func (s *Server) describe(t *table.Table, e game.Event) string {
	who := s.bot.Name()
	if e.Player == t.Seat() {
		who = "you"
	}
	line := who + ": " + string(e.Kind)
	if len(e.Cards) > 0 {
		line += " " + strings.Join(e.Cards, ", ")
	}
	if e.Score > 0 {
		line += fmt.Sprintf(" (score %d)", e.Score)
	}
	return line
}

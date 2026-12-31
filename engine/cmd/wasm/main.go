//go:build js && wasm

// Command wasm is the engine compiled to WebAssembly for the browser. It
// puts one object, globalThis.hwatu, on the page; each function takes and
// returns JSON text, and errors come back as {"error": "..."}:
//
//	hwatu.deck()                  all 48 cards
//	hwatu.score('["01-bright"]')  a pile's points by category
//	hwatu.newGame(seed, goFirst)  deal a game against greedy: {"game": n, "state": ...}
//	hwatu.play(n, "m2")           make a move in game n; the bot answers
//	hwatu.tool(n, name, argsJSON) unseen_cards, score_if or pile_breakdown
//	hwatu.endGame(n)              forget game n
//	hwatu.newShell()              start a terminal session: {"shell": n}
//	hwatu.shell(n, line)          run one typed command: {"text", "moves", ...}
//	hwatu.endShell(n)             forget session n
//
// A page may run several games at once (a demo and a practice game), so
// each has a number.
//
// Build it with scripts/build-wasm.sh. The work is done by package bridge,
// which is tested natively; this file only connects it to JavaScript.
package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	"github.com/devrei/hwatu-ai/engine/bridge"
	"github.com/devrei/hwatu-ai/engine/shell"
)

var (
	games  = map[int]*bridge.Game{}
	shells = map[int]*shell.Shell{}
	next   = 1 // shared by games and shells; a number names one of them only
)

func game(v js.Value) (*bridge.Game, error) {
	g, ok := games[v.Int()]
	if !ok {
		return nil, errNoGame
	}
	return g, nil
}

// reply turns a Go value, or an error, into the JSON text JavaScript gets.
func reply(v any, err error) any {
	if err != nil {
		b, _ := json.Marshal(map[string]string{"error": err.Error()})
		return string(b)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return reply(nil, err)
	}
	return string(b)
}

var (
	errNoGame  = errors.New("no such game: call newGame first")
	errNoShell = errors.New("no such session: call newShell first")
)

func main() {
	api := map[string]any{
		"deck": js.FuncOf(func(js.Value, []js.Value) any { return reply(bridge.Deck(), nil) }),
		"score": js.FuncOf(func(_ js.Value, args []js.Value) any {
			var ids []string
			if err := json.Unmarshal([]byte(args[0].String()), &ids); err != nil {
				return reply(nil, err)
			}
			return reply(bridge.Score(ids))
		}),
		"newGame": js.FuncOf(func(_ js.Value, args []js.Value) any {
			g, st := bridge.NewGame(uint64(args[0].Int()), args[1].Bool())
			id := next
			next++
			games[id] = g
			return reply(map[string]any{"game": id, "state": st}, nil)
		}),
		"play": js.FuncOf(func(_ js.Value, args []js.Value) any {
			g, err := game(args[0])
			if err != nil {
				return reply(nil, err)
			}
			return reply(g.Play(args[1].String()))
		}),
		"tool": js.FuncOf(func(_ js.Value, args []js.Value) any {
			g, err := game(args[0])
			if err != nil {
				return reply(nil, err)
			}
			return reply(g.Tool(args[1].String(), json.RawMessage(args[2].String())))
		}),
		"endGame": js.FuncOf(func(_ js.Value, args []js.Value) any {
			delete(games, args[0].Int())
			return reply(true, nil)
		}),
		"newShell": js.FuncOf(func(js.Value, []js.Value) any {
			id := next
			next++
			shells[id] = shell.New()
			return reply(map[string]int{"shell": id}, nil)
		}),
		"shell": js.FuncOf(func(_ js.Value, args []js.Value) any {
			s, ok := shells[args[0].Int()]
			if !ok {
				return reply(nil, errNoShell)
			}
			return reply(s.Run(args[1].String()), nil)
		}),
		"endShell": js.FuncOf(func(_ js.Value, args []js.Value) any {
			delete(shells, args[0].Int())
			return reply(true, nil)
		}),
	}
	js.Global().Set("hwatu", js.ValueOf(api))
	select {} // keep the Go program alive so the functions stay callable
}

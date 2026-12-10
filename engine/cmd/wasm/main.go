//go:build js && wasm

// Command wasm is the engine compiled to WebAssembly for the browser. It
// puts one object, globalThis.hwatu, on the page; each function takes and
// returns JSON text, and errors come back as {"error": "..."}:
//
//	hwatu.deck()                  all 48 cards
//	hwatu.score('["01-bright"]')  a pile's points by category
//	hwatu.newGame(seed, goFirst)  deal a practice game against greedy
//	hwatu.play("m2")              make a move; the bot answers
//	hwatu.tool(name, argsJSON)    unseen_cards, score_if or pile_breakdown
//
// Build it with scripts/build-wasm.sh. The work is done by package bridge,
// which is tested natively; this file only connects it to JavaScript.
package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	"hwatu-ai/bridge"
)

var current *bridge.Game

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

var errNoGame = errors.New("no game yet: call newGame first")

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
			current = g
			return reply(st, nil)
		}),
		"play": js.FuncOf(func(_ js.Value, args []js.Value) any {
			if current == nil {
				return reply(nil, errNoGame)
			}
			return reply(current.Play(args[0].String()))
		}),
		"tool": js.FuncOf(func(_ js.Value, args []js.Value) any {
			if current == nil {
				return reply(nil, errNoGame)
			}
			return reply(current.Tool(args[0].String(), json.RawMessage(args[1].String())))
		}),
	}
	js.Global().Set("hwatu", js.ValueOf(api))
	select {} // keep the Go program alive so the functions stay callable
}

# Hwatu Arena

[![Tests](https://github.com/devrei/hwatu-ai/actions/workflows/tests.yml/badge.svg)](https://github.com/devrei/hwatu-ai/actions/workflows/tests.yml)
[![Site](https://github.com/devrei/hwatu-ai/actions/workflows/pages.yml/badge.svg)](https://github.com/devrei/hwatu-ai/actions/workflows/pages.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/devrei/hwatu-ai/engine.svg)](https://pkg.go.dev/github.com/devrei/hwatu-ai/engine)
[![MIT licensed](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

AI agents play **Go-Stop** (고스톱), the Korean card game. One language model
plays seven characters: they choose whether to play, commentate or watch;
the players play; the commentator narrates in English and Korean; the
spectators predict the winner. Code checks every answer, and every game can be
replayed in the browser.

![A recorded game in the replay viewer: gogo calls go a second time, with his own reason, the bilingual commentary and the board.](docs/images/replay.webp)

**See it:** [devrei.github.io/hwatu-ai](https://devrei.github.io/hwatu-ai/):
recorded games, an interactive rules page and the story of each month's
cards, in English, Korean and Mexican Spanish.

Everything on this page and on the site is a **recorded run** of a real
model (`gpt-oss:20b` on one laptop, December 2026), never simulated output.

**Project status:** public research preview. The deterministic game engine,
replay verification and static site are tested and versioned. The AI pipeline
still assumes a local Ollama server, the published evaluation sample is small,
and the module API may change before `engine/v1.0.0`. See the
[production-readiness plan](docs/PRODUCTION.md) for the boundary between the
public showcase and a hosted service.

## What happens in a match

1. **Lobby.** Each agent gets an invitation (its character, its record, the
   open seats) and answers in JSON with a role and a reason. The lobby checks
   every answer like a move: an unknown role or a full seat is refused with
   the reason, and the agent tries once more.
2. **Game.** On each turn the player sees only what a real player would see
   (its hand, the table, both piles) and picks one of the legal moves, with a
   reason. A referee refuses moves that were not offered; the agent is told
   why and asked again.
3. **Commentary.** After the game, code picks the moments worth a line (a
   bright captured, a sweep, a go call, the result) and the facts of each.
   The commentator writes one English and one Korean line per moment. Each
   line is then checked twice:
   - by code: every number must be in that moment's facts, every game term
     (뻑, 고박, sweep…) must have happened by then, English must be English and
     Korean must be Korean;
   - by a judge model, which reads the line against its facts and rejects
     mix-ups such as the wrong player being ahead.
   A line that fails is sent back once with the reasons; if it fails again it
   is dropped and kept, with its problems, for review.
4. **Predictions.** Spectators say who will win, and how sure they are,
   before the game and right after each go call. Forecasts are scored with
   the Brier score once the result is known.
5. **Replay.** A game is exported as one JSON file. The export replays every
   recorded answer through the engine and refuses to write the file if the
   result differs, so a published replay cannot have been edited.

## Tools: function calling and MCP

A player can also be given **tools** that answer questions a strong player
works out in their head. Each tool reads only that player's own view of the
game, so none can reveal the opponent's hand or the draw pile:

| Tool | Answers |
|---|---|
| `unseen_cards(month)` | Which of the month's 4 cards are still unseen (in the opponent's hand or the draw pile) |
| `score_if(move)` | What a move captures and the score afterwards, before the flip |
| `pile_breakdown(me \| opponent)` | Points by category, and how many more are needed before stopping (7) |
| `play_move(move, reason)` | Makes the move and ends the decision |

The same tools are offered two ways:

- **Function calling** (`-tools`): our agent offers them to the model through
  Ollama. The model asks for a tool, the agent runs it and sends back the
  result, until the model calls `play_move`. Every call and its result is
  saved with the decision.
- **MCP** (`cmd/mcp`): a Model Context Protocol server publishes the same
  tools, plus `new_game` and `my_turn`, so any MCP client, such as Claude
  Code, can play against the greedy bot.

The model never runs code in either case. It only asks, and this program
decides what to answer.

## Results so far

Small samples from one model; read them as a first look, not a ranking.

**Against a simple bot.** The greedy bot takes the most valuable capture
every turn. It beats a random player 423–72 (84.6% of 500 games). Three
characters, 50 games each against greedy:

| Character | Style | Wins | Seconds per decision |
|---|---|---|---|
| professor | probability, calm | 22 of 50 | 5.8 |
| gogo | loves to call go | 20 of 50 | 7.1 |
| halmeoni | careful, 50 years of play | 19 of 50 | 5.7 |

Across the 150 games no reply was invalid JSON. Four times an answer named a
move that was not offered; the referee asked again, and no game was forfeited.

**In the lobby,** the choices fit the characters. Gogo always took a seat
(*"게임이야, 승리의 스릴을 즐기려면 플레이어가 제일 좋지!"*); imo joined *"to stop
gogo from taking another holiday victory"*; the professor chose to watch
*"and predict outcomes based on probability"*.

**The recorded game.** Gogo led 7–0 and called go, then called go again at
8–3. Imo swept the table, took a junk card from gogo's pile, and stopped at
8–7. Because gogo had called go and lost (go-bak, 고박), the 8 points
doubled to 16. Gogo's character decided the game.

**Forecasts.** Across the three games of that match (5 forecasts each;
0 is perfect, 0.25 is always saying 50/50):

| Spectator | Brier score |
|---|---|
| professor | 0.21 |
| halmeoni | 0.29 |
| rookie | 0.30 |
| chatterbox | 0.33 |

After gogo's second go call, the professor and halmeoni switched to imo;
rookie and chatterbox stayed with the leader and were wrong.

**Commentary checks.** In the latest runs, 15 of 19 lines passed both checks
first time, 3 passed after one rewrite and 1 was dropped. The judge caught,
for example, a line saying imo had pulled ahead while gogo led 1–0. With
`gpt-oss:20b` as the judge, high reasoning effort catches clearly more than
low, at about 30 times the time (5 minutes against 10 seconds a game).

## The website

A static site, built from the replay files and the engine itself:

- **Games:** every published game in a replay viewer: the board at each
  step, the chat with each player's reasons and tool calls, the commentary,
  and the spectators' forecasts as they changed.
- **Rules:** an interactive page run by the engine, compiled to
  WebAssembly: explore the deck, try a match, count a pile's points.
- **Cards:** one page per month: its four cards, what each counts for, and
  the plant's story, with cited sources.
- **How it works**, **Technical details** and a **Design system** page.

Each page has its own share image, and the replay's Share button gives a
link that opens the game at that exact move.

## Use the engine in your own code

The rules engine is a Go module anyone can use: build your own bot, app or
analysis on it. It needs Go 1.26.

```sh
go get github.com/devrei/hwatu-ai/engine
```

```go
import "github.com/devrei/hwatu-ai/engine/game"

g := game.New(1, game.DefaultRules()) // same seed, same deal
for g.Phase() != game.Over {
	g.Apply(g.LegalMoves()[0]) // your bot chooses here
}
fmt.Println(g.Result())
```

- [`hwatu`](https://pkg.go.dev/github.com/devrei/hwatu-ai/engine/hwatu): the
  48-card deck and Go-Stop pile scoring.
- [`game`](https://pkg.go.dev/github.com/devrei/hwatu-ai/engine/game): a
  two-player Matgo referee. It offers the legal moves, applies them and
  reports every event; `ViewFor` shows a player only what they could see at
  a real table.

## Run it

You need [Go](https://go.dev/) 1.26, [Node.js](https://nodejs.org/) 20 or
later, and, for the AI parts, [Ollama](https://ollama.com/) with a model:

```sh
ollama pull gpt-oss:20b
```

The Go commands run from `engine/`. Bots only, no model needed:

```sh
cd engine
go run ./cmd/arena -games 500 -a greedy -b random
```

A full match, then commentary, predictions and a replay file:

```sh
go run ./cmd/lobby -games 3          # agents choose roles, the players play
go run ./cmd/commentate -match 0     # 0 means the latest match
go run ./cmd/predict -match 0
go run ./cmd/replay                  # list the match's games
go run ./cmd/replay -game 12 -out ../replays/my-game.json
```

With tools (function calling):

```sh
go run ./cmd/arena -games 1 -a professor -b greedy -tools
```

Games are saved in `engine/data/arena.db` (SQLite, not committed). A whole match
can be exported with `go run ./cmd/replay -match 0`, which writes to
`engine/data/scenes/`.

The website reads every file in `replays/` and runs the engine compiled to
WebAssembly, so it needs Go too. From the repo root:

```sh
cd web
npm install
npm run dev        # http://localhost:3000/en/ (builds the engine to WebAssembly first)
npm run build      # static site in web/out/, for any static host
```

To play from Claude Code over MCP, build the server and add it, from
`engine/`:

```sh
go build -o bin/hwatu-mcp ./cmd/mcp
claude mcp add hwatu -- "$PWD/bin/hwatu-mcp"
```

Then ask Claude to play a game of Hwatu. `-bot random` gives an easier
opponent. Each finished game is verified and saved to `engine/data/arena.db`
with every lookup and reason, so it can be exported and replayed like any
other. MCP clients report their program's name but not their model, so the
player's name is marked as self-reported.

Tests: `go test ./...` in `engine/`. In `web/`, `npm test` runs the module
and component tests (the components use the real engine, built to
WebAssembly first), and `npm run test:e2e` builds the site and checks it in
a browser, at desktop and phone sizes.
GitHub Actions runs the Go, web and browser tests on pushes and pull requests,
and publishes the site to GitHub Pages from `main`.

## How the code is organised

```mermaid
flowchart LR
    Model["Ollama model"] <--> Agents["AI agents"]
    Agents <--> Referee["Move referee"]
    Referee <--> Engine["Go game engine"]
    Referee --> Store["SQLite game records"]
    Store --> Export["Replay verification and export"]
    Engine --> Export
    Export --> Replays["Replay JSON"]
    Replays --> Viewer["Static web viewer"]
    Engine --> WASM["WebAssembly build"]
    WASM --> Viewer
    Client["MCP client"] <--> MCP["MCP server"]
    MCP <--> Engine
```

The site plays recorded games; its interactive rules page also runs the
engine in the browser through WebAssembly.

| Folder | What it does |
|---|---|
| `engine/` | The Go module: the game, the agents and every command-line tool |
| `engine/hwatu/` | The 48-card deck and Go-Stop pile scoring |
| `engine/game/` | The two-player (Matgo) engine; emits events such as `ppeok` and `go`, never sentences |
| `engine/arena/` | Bots, matches, the referee, decision logs, replay checks and board frames |
| `engine/view/` | What one player sees and can ask: the situation as text, the legal moves and the game tools |
| `engine/agents/` | The characters and the Ollama client; prompts, answer parsing, retries, the tool loop |
| `engine/lobby/` | Role choice, checked like a move |
| `engine/commentary/` | Moments, the fact checker, the judge and the commentator |
| `engine/spectate/` | Winner forecasts and Brier scores |
| `engine/store/` | SQLite storage and the replay export |
| `engine/table/` | One game an outside player drives a move at a time, against a bot |
| `engine/mcpserver/` | The MCP server: the game tools for any MCP client |
| `engine/bridge/` | The engine as plain values for the browser; `cmd/wasm` compiles it to WebAssembly |
| `engine/cmd/` | Command-line tools: `arena`, `lobby`, `commentate`, `predict`, `replay`, `mcp`, `wasm` |
| `web/` | The website (Next.js, static export; English, Korean and Mexican Spanish) |
| `replays/` | Published recorded games: written by the engine, read by the web |
| `assets/cards/` | The card art, shared by the web and the docs |

New to the game? [docs/HOW-TO-PLAY.md](docs/HOW-TO-PLAY.md) explains the rules
the engine uses. New to Go? [docs/GO-PRIMER.md](docs/GO-PRIMER.md) covers just
enough to read this repo.

## Limits

- One model plays every part, including the judge of its own commentary; a
  judge from another model may catch different mistakes.
- The samples are small: 50 games per character, one recorded match.
- The players' and spectators' own reasons are shown as they said them and
  are not fact-checked; some are wrong (one spectator expected a 12-point
  target, which does not exist).
- Korean commentary is written by the model and has not been reviewed by a
  fluent speaker.
- The Mexican Spanish site was translated by an AI model and has not been
  reviewed by a native speaker. Games were recorded with English and Korean
  commentary only, so Spanish pages show the English lines.

## Credits and licence

The card images were generated for this project; how each was made is in
[assets/cards/GENERATION.md](assets/cards/GENERATION.md). Code and images are
under the [MIT licence](LICENSE). Contributions are welcome; start with
[CONTRIBUTING.md](CONTRIBUTING.md). Please report vulnerabilities as described
in [SECURITY.md](SECURITY.md).

# Go primer for TypeScript developers

Just enough Go to read this repo. Each idea points to where the code uses it.
The official interactive tutorial is [A Tour of Go](https://go.dev/tour/).

## Running things

The Go code lives in `engine/`; run these from there (`cd engine`).

| Command | What it does |
|---|---|
| `go run ./cmd/arena` | Compile and run the arena program |
| `go test ./...` | Run every test in every folder (`...` means "and below") |
| `go vet ./...` | Catch common mistakes, like a linter |
| `gofmt -w .` | Format all code; Go has one official style |
| `go mod tidy` | Add or remove dependencies in `go.mod` / `go.sum` (like `package.json` / lock file) |

## Packages = folders

Every folder is a **package** (`hwatu/`, `game/`, `arena/`…). Files in the same
folder share everything. Other packages import it by path:
`import "github.com/devrei/hwatu-ai/engine/game"`, then use `game.New(...)`.

**Capital letter = exported (public).** `game.New` can be used from other
packages; `game.fourOfAMonth` cannot. There are no `export` or `private` keywords.
See `game/game.go`: the `Game` struct's fields are lowercase so only the
referee can change them.

## Types

```go
type Card struct {        // like a TypeScript interface/type with fields
    ID    string
    Month int
}
c := Card{ID: "01-bright", Month: 1}   // := declares and assigns, type inferred
var n int                               // var declares; starts at the zero value (0, "", false, nil)
```

No `null` for plain values: an `int` is always a number, a `string` is never
null. Only pointers, slices, maps and interfaces can be `nil`.

**Enums** don't exist; the pattern is a named int plus `iota` (counts 0, 1, 2…).
See `Kind` in `hwatu/deck.go`.

## Slices and maps

```go
cards := []Card{}            // slice: a growable list, like an array in TS
cards = append(cards, c)     // append returns the new slice; always reassign
first := cards[0]
part := cards[2:5]           // items 2, 3, 4
count := map[int]int{}       // map: like Record<number, number> or Map
count[1]++
v, ok := count[7]            // "comma ok": ok is false if the key is missing
```

## Functions, methods and multiple returns

```go
func add(a, b int) int { return a + b }

func (c Card) Points() int { ... }   // a method: Points belongs to Card
func (g *Game) Apply(m Move) error   // *Game: a pointer, so the method can change the game

func CardByID(id string) (Card, bool)  // functions can return several values
c, ok := hwatu.CardByID("01-bright")
```

**Pointers** (`*Game`, `&Game{...}`): pass the real object instead of a copy.
Methods that change state use pointer receivers. See `game/game.go`.

## Errors instead of exceptions

```go
s, err := store.Open(path)
if err != nil {
    return err   // pass it up; there is no try/catch
}
```
Errors are ordinary values. `errors.Is(err, game.ErrIllegal)` checks which
error it is. See `engine/cmd/arena/main.go`, where `run()` returns errors and `main()`
prints them once.

`defer db.Close()` runs when the function exits, like a `finally` block.

## Interfaces are implicit

```go
type Player interface {
    Name() string
    Choose(view game.View, legal []game.Move) game.Move
}
```
Any type with these two methods **is** a Player. No `implements` keyword.
`Random`, `Greedy` and `agents.Agent` are all Players, so the arena can run
any of them. See `arena/player.go`.

Checking the real type behind an interface: `ag, ok := p.(*agents.Agent)`
(a *type assertion*). See the end of `engine/cmd/arena/main.go`.

## Switch and loops

```go
switch {                 // switch with no value: the first true case runs
case n == 5: ...
case n >= 3: ...
}                        // no fallthrough, no break needed

for i := 0; i < 10; i++ {}   // classic loop
for i, c := range cards {}   // like cards.forEach((c, i) => ...)
for i := range 10 {}         // 0..9
for g.Phase() != Over {}     // a "while" loop is just for
```

## JSON

Struct tags say which JSON key a field uses:
```go
type Move struct {
    Action Action `json:"action"`
    Card   string `json:"card,omitempty"` // omitempty: leave out when empty
}
```
`json.Marshal(v)` turns a value into JSON; `json.Unmarshal(data, &v)` fills
`v` from JSON. See `agents/agent.go`.

## Tests

A file ending in `_test.go` holds tests; each test is `func TestXxx(t *testing.T)`.
The usual style is a **table**: a list of cases, then one loop that runs them
with `t.Run(name, ...)`. See `hwatu/hwatu_test.go`.

- `t.Errorf(...)` reports a failure and continues.
- `t.Fatalf(...)` reports a failure and stops this test.
- `t.TempDir()` gives a folder that is deleted afterwards.
- `httptest.NewServer` starts a fake web server; see `agents/agent_test.go`.

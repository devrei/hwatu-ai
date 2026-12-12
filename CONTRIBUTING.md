# Contributing

Hwatu Arena is a research project with a deterministic Go engine and a static
Next.js presentation layer. Small, focused changes with tests are easiest to
review.

## Before opening a change

- Use an issue for a new rule interpretation, public API change or substantial
  product feature. A short proposal prevents incompatible work.
- Do not commit model databases, generated site output, local binaries or the
  original PNG card assets. The repository `.gitignore` excludes them.
- Do not hand-edit a published replay. Generate it through `cmd/replay`; export
  validation is part of the project's evidence chain.
- Keep prompts, model names and generation settings with results when adding
  AI-generated material. The project should distinguish recorded evidence from
  authored examples.

## Local checks

The engine requires the Go version in `engine/go.mod`. The site requires
Node.js 20 or later and also invokes Go to compile the engine to WebAssembly.

```sh
cd engine
go vet ./...
go test ./...

cd ../web
npm ci
npm run lint
npm test
npm run build
```

Run `npm run test:e2e` before submitting a change to navigation, sharing,
localisation, replay rendering or the interactive rules experience. It tests
both a root deployment and the GitHub Pages base-path deployment in CI.

Ollama is only needed for changes that exercise model-backed agents. Unit
tests, bots, replay verification and the website do not contact a model.

## Project conventions

- Engine behavior belongs in Go. The browser uses the same engine through
  WebAssembly rather than reimplementing rules in TypeScript.
- Prefer deterministic seeds and table-driven tests for game behavior.
- A player may only receive `game.ViewFor` data. Never expose the opponent's
  hand or draw pile through a prompt, tool or log.
- Add user-visible text to all three message files: English, Korean and Mexican
  Spanish. Note unreviewed translations honestly.
- Generated TypeScript engine types come from `engine/cmd/tsgen`; do not maintain
  a second handwritten contract.

By contributing, you agree that your contribution is licensed under the
repository's [MIT licence](LICENSE).

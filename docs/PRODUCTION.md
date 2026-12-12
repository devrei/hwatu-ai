# Production readiness

Hwatu Arena is already production-built as a static public exhibit: the site
has no runtime backend, every published game is a checked replay, and the same
Go rules engine powers generation, verification and the browser experience.
It is not yet a hosted game or a general-purpose model evaluation platform.

This distinction keeps the public claim precise:

| Surface | Current promise | Before calling it stable |
|---|---|---|
| Static site | Reproducible build, no accounts or server data | Accessibility audit, performance budgets and deployment smoke check |
| Rules engine | Deterministic, tested and tagged Go module | Freeze the public API and publish `engine/v1.0.0` compatibility policy |
| Replay format | Re-executed before export; published fixtures tested | Versioned schema, migration policy and limits for untrusted input |
| AI match runner | Local Ollama workflow with recorded prompts and replies | Provider interface, declarative run config, cancellation and cost/token accounting |
| MCP server | Local stdio server against the same referee | Threat model, session/resource limits and compatibility tests with supported clients |
| Evaluation | Transparent small-sample results | Repeatable benchmark manifests, multiple models/seeds and statistical summaries |

## Product boundary

The near-term product is an **inspectable AI game laboratory**, not an online
casino or real-time multiplayer game. Its useful promise is that an outsider
can trace a model decision from the information it saw, through the referee,
to a deterministic game state and a verified replay.

That promise implies four invariants:

1. A player never sees hidden state through prompts, tools or logs.
2. Illegal structured output is rejected explicitly, never silently repaired
   into a different move.
3. A published replay must reproduce the recorded result in the engine.
4. Generated commentary and forecasts retain their provenance and validation
   outcome.

Changes that weaken one of these invariants need an explicit design decision,
not just a passing UI test.

## Milestones

### 1. Reproducible research runs

- Add a checked-in run manifest for model, quantisation, seed, prompts, rules
  and sampling settings.
- Give every match and replay a stable ID derived from its inputs.
- Record latency, retries, token counts and tool calls in a machine-readable
  summary.
- Add a command that verifies every replay in a directory and emits a report.

Exit criterion: another operator can reproduce the non-model parts exactly and
can compare a new model run without reverse-engineering local commands.

### 2. Stable engine and replay contracts

- Define which Go packages are public and move implementation-only APIs behind
  `internal/` where practical.
- Publish a JSON Schema and explicit version for replay files.
- Fuzz the move parser, replay loader and core game state transitions.
- Document supported Go versions and the deprecation window.

Exit criterion: `engine/v1.0.0` and replay schema v1 can evolve without breaking
known consumers silently.

### 3. Safe provider and MCP boundaries

- Put model invocation behind a provider interface; keep Ollama as the first
  adapter and test adapters with recorded HTTP fixtures.
- Add context cancellation, bounded response sizes, configurable timeouts and
  structured errors across model calls.
- Write a threat model for hostile model output, replay files and MCP clients.
- Add session limits and an operator-visible audit log to the MCP server.

Exit criterion: malformed or adversarial inputs fail closed without exposing
hidden state, exhausting unbounded resources or corrupting stored matches.

### 4. Portfolio-grade public release

- Publish a short architecture decision record for the shared Go/WASM engine.
- Add an end-to-end deployment smoke check against the Pages artifact.
- Review Korean and Mexican Spanish product copy with fluent speakers.
- Capture a release demo and publish versioned release notes with benchmark
  manifests.

Exit criterion: a visitor understands the claim in one minute, a developer can
run the deterministic demo in ten minutes, and a reviewer can audit one match
from inputs to replay.

## Explicit non-goals for the first stable release

- Accounts, matchmaking, payments or wagering.
- A public endpoint that proxies arbitrary prompts to paid model providers.
- Claims that a small character benchmark ranks models generally.
- Hiding model mistakes to make the experience appear more capable.

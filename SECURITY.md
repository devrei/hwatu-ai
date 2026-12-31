# Security policy

Hwatu Arena is currently a research preview, not a hosted multiplayer service.
The published website is a static export: it has no accounts, cookies, database
or server-side model access. Model-backed commands and SQLite data stay on the
operator's machine unless the operator publishes an exported replay.

## Reporting a vulnerability

Please do not open a public issue for a vulnerability or for a replay that may
contain private information. Use GitHub's **Report a vulnerability** action on
the repository's Security tab to send the maintainer a private report. Include:

- the affected command, package or page;
- a minimal reproduction and expected impact;
- whether a malicious replay, model response or MCP client is involved; and
- any suggested mitigation.

Reports about leaked hidden cards, unsafe path or file handling, replay
integrity bypasses, prompt/tool boundary violations and MCP data exposure are
especially relevant.

## Operator responsibilities

- Treat model output and imported replay JSON as untrusted input.
- Review replay exports before publication. Reasons, commentary, tool calls and
  self-reported client metadata are intentionally included.
- Do not expose Ollama beyond trusted interfaces. The MCP server uses stdio;
  only register it with clients and workspaces you trust.
- Keep Go, Node.js and dependencies current. Dependabot tracks the three
  dependency ecosystems used here.

Security fixes are made on the current `main` branch. No older release line is
currently maintained separately.

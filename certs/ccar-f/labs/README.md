# CCAR-F labs

Each lab practices a few task statements from `../blueprint.md`. The labs build on each other: lab 01's support agent comes back in labs 02, 04 and 08.

| Lab | Covers | Week |
|---|---|---|
| [00 Setup](00-setup/README.md) | API access, first request, `stop_reason`, `usage` | 1 |
| [01 Agentic loop](01-agentic-loop/README.md) | 1.1, 1.4, 2.1, 5.2 | 2 |
| [02 Hooks and enforcement](02-hooks-enforcement/README.md) | 1.4, 1.5 | 2 |
| [03 Multi-agent research](03-multi-agent-research/README.md) | 1.2, 1.3, 1.6, 2.3, 5.3, 5.6 | 3 |
| [04 MCP server](04-mcp-server/README.md) | 2.1, 2.2, 2.3, 2.4 | 4 |
| [05 Claude Code configuration](05-claude-code-config/README.md) | 1.7, 2.5, 3.1–3.5, 5.4 | 5 |
| [06 CI review](06-ci-review/README.md) | 1.6, 3.6, 4.6 | 5 |
| [07 Structured extraction](07-structured-extraction/README.md) | 4.1–4.5, 5.5 | 6 |
| [08 Context and reliability](08-context-reliability/README.md) | 5.1, 5.2, 5.3, 5.5, 5.6 | 7 |

## Rules

- Write the code yourself. `/cert-study review <path>` reviews it against the acceptance criteria, and `/cert-study lab <NN>` gives hints.
- Labs are in Go (one module: `go.mod` in this folder; run `go run ./<lab-dir>`). Lab 03 is TypeScript, because the Claude Agent SDK has no Go version. Labs 02, 05 and 06 configure Claude Code and work with any language.
- Never commit keys. `.env` is gitignored.
- The API calls in these labs cost money, so watch `usage` in responses. Each lab is designed to stay well under a few dollars.

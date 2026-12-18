# CCDV-F resources

## Official (authoritative)

- **Exam page and registration:** https://anthropic-partners.skilljar.com/claude-certified-developer-foundations-certification
- **Exam guide v1.1 (effective 2026-12-07):** linked in `cert.md`. Keep a personal copy in `data/ccdv-f/private/`. Don't commit it to the public repo.
- **Partner Academy prep path:** "Claude Certified Developer – Foundations Prep" on the Partner Academy.
- **Claude API docs:** https://platform.claude.com/docs
  - Messages, streaming events, stop reasons, errors and retries.
  - Tool use, structured outputs, prompt caching, Message Batches.
  - Files API, citations, models and pricing, adaptive thinking and effort.
  - API keys and workspaces, Managed Agents.
- **Claude Code docs:** https://code.claude.com/docs
  - Settings and precedence, permission modes, memory.
  - Skills, plugins, hooks, subagents.
  - Headless mode, GitHub Actions.
- **Claude Agent SDK docs:** https://code.claude.com/docs/en/agent-sdk
- **Model Context Protocol:** https://modelcontextprotocol.io
  - Spec, transports, authorization.
- **Go SDK:** https://github.com/anthropics/anthropic-sdk-go (see `examples/`)
- **MCP Go SDK:** https://github.com/modelcontextprotocol/go-sdk

## Courses

- **Anthropic Academy (free):** https://anthropic.skilljar.com
  - Building with the Claude API, Introduction to Model Context Protocol, Claude Code in Action.

## Community (unofficial; check that they follow guide v1.1, since many still describe v1.0)

- https://github.com/preporato/claude-certification-guide (ccdv-f)
  - A study guide updated for v1.1.

## How the skills use this file

`/cert-study` and `/cert-quiz` fetch pages from the **Official** section to verify product facts before teaching them.

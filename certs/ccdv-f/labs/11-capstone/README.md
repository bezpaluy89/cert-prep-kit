# Lab 11: capstone, shipping one Claude agent end to end

**Covers:** all domains. This is the build the official guide recommends: a tool-using agent or workflow with custom tools or an MCP server, structured outputs, prompt caching, an eval against a golden set, and deterministic guardrails.

Pick one problem from your real work, for example triaging failing CI runs, answering questions over internal runbooks, or summarizing incident timelines. Build it in Go, reusing your earlier labs.

## Must have

- [ ] **Architecture decision.** One page: workflow or agent, the runtime, and the model tier and effort, each with the reasons (1.1, 5.2).
- [ ] **Tools.** At least 2 custom tools or an MCP server, with shaped responses and structured errors (8.x).
- [ ] **Structured output.** Validated in code, with a safe fallback path (6.3).
- [ ] **Prompt caching.** Layered breakpoints, with the hit rate shown from usage (5.3).
- [ ] **Guardrails.** At least one destructive or sensitive action is gated in code or by a hook, and the gate is tested adversarially (7.2).
- [ ] **Eval.** A golden set of at least 25 cases, per-slice results, and a calibrated judge where one is needed. It runs with one command (4.1).
- [ ] **Resilience.** Correct streaming termination, error-class handling, and no key outside the server (2.4, 7.3).
- [ ] **Claude Code.** Project CLAUDE.md, one skill or hook for working on the project, and a CI job that runs the eval (3.x, 2.3).

## Deliverable

- `README.md` with the architecture decision, a run guide, eval results, and the cost per request.
- This makes a good public portfolio piece, so keep it free of secrets and of real customer data.

# Lab 03: a multi-agent research system

**Covers:**
- 1.2 orchestration
- 1.3 subagents and context passing
- 1.6 decomposition
- 2.3 tool distribution
- 5.3 error propagation
- 5.6 provenance

**Scenario:** S3, a multi-agent research system

Build a coordinator that answers a research question by delegating to specialized subagents. Use the **Claude Agent SDK**. It ships for TypeScript (`@anthropic-ai/claude-agent-sdk`) and Python (`claude-agent-sdk`), not Go, so this one lab is in TypeScript. The exam tests Agent SDK concepts (subagent definitions, the tool that spawns them, hooks, sessions), so use the real SDK rather than rebuilding it in Go. Put the code in `03-multi-agent-research/` with its own `package.json`.

## Design

```
coordinator (no web tools; decomposes, delegates, merges, checks coverage)
├── searcher    tools: web search / fetch only       -> sources + extracted claims
├── analyst     tools: Read only (local notes/docs)   -> claims from local material
└── writer      tools: none                           -> final report from merged claims
```

## Tasks

1. **Decompose.** The coordinator turns the question into 3–5 subquestions and writes them to `plan.json`, so you can inspect them.
2. **Pass context explicitly.** Each subagent's prompt contains everything it needs: the subquestion, scope, output format and constraints. Show in `NOTES.md` that a subagent **can't** see the coordinator's conversation (AP11).
3. **Run in parallel.** The searcher and analyst work on independent subquestions at the same time.
4. **Return structured results.** Subagents return JSON: `claims[]`, each with `text`, `source_url_or_path`, `source_date` and `confidence_basis`.
5. **Check coverage.** The coordinator compares results with `plan.json`. If a subquestion has no claims, it re-delegates once with a refined prompt.
6. **Handle errors.** Force one subagent to fail (for example a bad URL or a missing file). The coordinator must:
   - record *what* failed and *why*;
   - continue with partial results;
   - mark the gap in the final report, instead of failing silently (AP07) or aborting everything.
7. **Keep provenance.** Every statement in the final report cites its source. Conflicting claims are shown side by side, with dates.

## Acceptance criteria

- [ ] Each subagent has only the tools its job needs.
- [ ] The parallel run is visible in the logs or timing.
- [ ] The forced failure produces a report that names the gap.
- [ ] No uncited statement appears in the final report.
- [ ] `NOTES.md` covers when you'd use fixed prompt chaining here instead of dynamic decomposition.

## Hints

- Agent SDK docs: https://code.claude.com/docs/en/agent-sdk (overview, subagents, permissions, sessions).
- Start with the coordinator and one subagent, then add the rest.
- Keep the question small, so a run stays cheap.

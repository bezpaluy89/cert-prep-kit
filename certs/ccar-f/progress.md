# CCAR-F progress

Status values: `todo`, `learning`, `done`. Confidence runs from 1 to 5 and is self-rated after each quiz. The skills update this table.

| ID | Task statement | Status | Confidence | Last quiz | Last studied |
|---|---|---|---|---|---|
| 1.1 | Run an agentic loop driven by `stop_reason`, returning tool results by `tool_use_id` and flagging errors with `is_error` | todo | - | - | - |
| 1.2 | Orchestrate multiple agents hub-and-spoke: the coordinator decomposes, delegates, aggregates and handles errors | todo | - | - | - |
| 1.3 | Spawn subagents and pass them the context they need explicitly, since they inherit none; run them in parallel | todo | - | - | - |
| 1.4 | Enforce workflows in code (prerequisites, gates) instead of prompts; write structured handoffs to humans | todo | - | - | - |
| 1.5 | Use hooks (PreToolUse, PostToolUse, Stop) to block, allow or transform tool calls and results | todo | - | - | - |
| 1.6 | Choose between fixed prompt chaining and dynamic decomposition; split large reviews per file, then do a cross-file pass | todo | - | - | - |
| 1.7 | Manage sessions: resume, fork, or start fresh with a structured summary when context goes stale | todo | - | - | - |
| 2.1 | Write tool descriptions that make selection unambiguous: purpose, inputs, outputs, edge cases, and how it differs from sibling tools | todo | - | - | - |
| 2.2 | Return structured errors with a category, whether it's retryable, and a message; tell "no results" apart from "failed" | todo | - | - | - |
| 2.3 | Distribute tools across agents (about 4–5 per agent) and choose a `tool_choice` mode | todo | - | - | - |
| 2.4 | Configure MCP servers: transports, scopes (`.mcp.json` vs user vs local), secrets through env expansion | todo | - | - | - |
| 2.5 | Use Claude Code built-in tools well (Grep vs Glob vs Read vs Edit vs Bash) and explore codebases incrementally | todo | - | - | - |
| 3.1 | Lay out the CLAUDE.md hierarchy (user, project, local, subdirectory), with imports and modular rules | todo | - | - | - |
| 3.2 | Build custom slash commands and skills, scope them to project or user, and decide skill vs command vs CLAUDE.md | todo | - | - | - |
| 3.3 | Write path-specific rules that load only for matching files | todo | - | - | - |
| 3.4 | Choose plan mode or direct execution; isolate noisy exploration in subagents | todo | - | - | - |
| 3.5 | Refine iteratively: concrete examples, test-driven loops, the interview-first pattern | todo | - | - | - |
| 3.6 | Run Claude Code in CI/CD: non-interactive `-p`, structured JSON output, context for CI, an independent reviewer | todo | - | - | - |
| 4.1 | Replace vague instructions with explicit criteria and boundary cases | todo | - | - | - |
| 4.2 | Use a few varied few-shot examples for ambiguous cases and formats | todo | - | - | - |
| 4.3 | Get structured output through JSON schemas (structured outputs or strict tools); use nullable and "unclear" values to avoid fabrication | todo | - | - | - |
| 4.4 | Run validation-retry loops that feed back specific errors; know when retrying can't help | todo | - | - | - |
| 4.5 | Use the Message Batches API: about 50% cheaper, no latency SLA, results matched by `custom_id`, resubmit only failures | todo | - | - | - |
| 4.6 | Review in multiple passes with independent instances instead of same-session self-review | todo | - | - | - |
| 5.1 | Keep critical facts available in long interactions: a facts block, trimmed tool output, careful placement | todo | - | - | - |
| 5.2 | Escalate on explicit criteria: the customer asks for a human, a policy gap, or repeated failure; ask clarifying questions when matches are ambiguous | todo | - | - | - |
| 5.3 | Propagate errors across agents with context and partial results instead of failing silently | todo | - | - | - |
| 5.4 | Manage context in large codebases: scratchpad files, subagent delegation, compaction, summaries | todo | - | - | - |
| 5.5 | Design human review: stratified sampling, per-category accuracy, confidence calibrated on labeled data | todo | - | - | - |
| 5.6 | Preserve provenance: map claims to sources, keep dates, flag conflicting sources | todo | - | - | - |

## Domain summary

| Domain | Weight | Done | Avg confidence | Last quiz % |
|---|---|---|---|---|
| D1 | 27% | 0/7 | - | - |
| D2 | 18% | 0/5 | - | - |
| D3 | 20% | 0/6 | - | - |
| D4 | 20% | 0/6 | - | - |
| D5 | 15% | 0/6 | - | - |

## Mock exams

| Date | Raw % | D1 | D2 | D3 | D4 | D5 | Session log |
|---|---|---|---|---|---|---|---|

## Readiness verdict

Not assessed yet. `/cert-review all` updates this section.

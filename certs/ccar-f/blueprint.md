# CCAR-F blueprint (own-words summary)

This file maps each domain to its task statements, the labs that practice them, and the anti-patterns that show up as wrong answers.

Task statement titles here are paraphrased. The IDs match the official exam guide v1.1 (checked 2026-12-18), which is linked in `cert.md` and `resources.md`.

`(overlaps ccdv-f X)` marks task statements that CCDV-F also tests. If you have already passed CCDV-F, cover these with a short review and a quiz instead of a full lesson.

## Scenarios (4 of these 6 appear on each exam)

| # | Scenario | Main domains |
|---|---|---|
| S1 | Customer support resolution agent | D1, D2, D5 |
| S2 | Code generation with Claude Code | D3, D5 |
| S3 | Multi-agent research system | D1, D2, D5 |
| S4 | Developer productivity tools | D2, D3, D1 |
| S5 | Claude Code in CI/CD | D3, D4 |
| S6 | Structured data extraction | D4, D5 |

## D1 Agentic Architecture & Orchestration (27%)

| ID | Task statement | Lab |
|---|---|---|
| 1.1 | Run an agentic loop driven by `stop_reason`, returning tool results by `tool_use_id` and flagging errors with `is_error` (overlaps ccdv-f 1.3) | 01 |
| 1.2 | Orchestrate multiple agents hub-and-spoke: the coordinator decomposes, delegates, aggregates and handles errors (overlaps ccdv-f 1.1) | 03 |
| 1.3 | Spawn subagents and pass them the context they need explicitly, since they inherit none; run them in parallel (overlaps ccdv-f 1.3) | 03 |
| 1.4 | Enforce workflows in code (prerequisites, gates) instead of prompts; write structured handoffs to humans (overlaps ccdv-f 1.2, 7.2) | 01, 02 |
| 1.5 | Use hooks (PreToolUse, PostToolUse, Stop) to block, allow or transform tool calls and results (overlaps ccdv-f 1.2, 7.2) | 02 |
| 1.6 | Choose between fixed prompt chaining and dynamic decomposition; split large reviews per file, then do a cross-file pass (overlaps ccdv-f 1.1) | 03, 06 |
| 1.7 | Manage sessions: resume, fork, or start fresh with a structured summary when context goes stale (overlaps ccdv-f 3.1) | 05 |

## D2 Tool Design & MCP Integration (18%)

| ID | Task statement | Lab |
|---|---|---|
| 2.1 | Write tool descriptions that make selection unambiguous: purpose, inputs, outputs, edge cases, and how it differs from sibling tools (overlaps ccdv-f 8.1) | 01, 04 |
| 2.2 | Return structured errors with a category, whether it's retryable, and a message; tell "no results" apart from "failed" (overlaps ccdv-f 8.1) | 04 |
| 2.3 | Distribute tools across agents (about 4–5 per agent) and choose a `tool_choice` mode (overlaps ccdv-f 8.1) | 03, 04 |
| 2.4 | Configure MCP servers: transports, scopes (`.mcp.json` vs user vs local), secrets through env expansion (overlaps ccdv-f 8.2) | 04 |
| 2.5 | Use Claude Code built-in tools well (Grep vs Glob vs Read vs Edit vs Bash) and explore codebases incrementally | 05 |

## D3 Claude Code Configuration & Workflows (20%)

| ID | Task statement | Lab |
|---|---|---|
| 3.1 | Lay out the CLAUDE.md hierarchy (user, project, local, subdirectory), with imports and modular rules (overlaps ccdv-f 2.3, 3.1) | 05 |
| 3.2 | Build custom slash commands and skills, scope them to project or user, and decide skill vs command vs CLAUDE.md (overlaps ccdv-f 3.2) | 05 |
| 3.3 | Write path-specific rules that load only for matching files (overlaps ccdv-f 3.2) | 05 |
| 3.4 | Choose plan mode or direct execution; isolate noisy exploration in subagents (overlaps ccdv-f 3.1) | 05 |
| 3.5 | Refine iteratively: concrete examples, test-driven loops, the interview-first pattern | 05 |
| 3.6 | Run Claude Code in CI/CD: non-interactive `-p`, structured JSON output, context for CI, an independent reviewer (overlaps ccdv-f 2.3) | 06 |

## D4 Prompt Engineering & Structured Output (20%)

| ID | Task statement | Lab |
|---|---|---|
| 4.1 | Replace vague instructions with explicit criteria and boundary cases (overlaps ccdv-f 6.2) | 07, 08 |
| 4.2 | Use a few varied few-shot examples for ambiguous cases and formats (overlaps ccdv-f 6.2) | 07 |
| 4.3 | Get structured output through JSON schemas (structured outputs or strict tools); use nullable and "unclear" values to avoid fabrication (overlaps ccdv-f 2.1, 6.3) | 07 |
| 4.4 | Run validation-retry loops that feed back specific errors; know when retrying can't help (overlaps ccdv-f 6.3) | 07 |
| 4.5 | Use the Message Batches API: about 50% cheaper, no latency SLA, results matched by `custom_id`, resubmit only failures (overlaps ccdv-f 2.1) | 07 |
| 4.6 | Review in multiple passes with independent instances instead of same-session self-review | 06 |

## D5 Context Management & Reliability (15%)

| ID | Task statement | Lab |
|---|---|---|
| 5.1 | Keep critical facts available in long interactions: a facts block, trimmed tool output, careful placement (overlaps ccdv-f 6.1) | 08 |
| 5.2 | Escalate on explicit criteria: the customer asks for a human, a policy gap, or repeated failure; ask clarifying questions when matches are ambiguous | 01, 08 |
| 5.3 | Propagate errors across agents with context and partial results instead of failing silently | 03, 08 |
| 5.4 | Manage context in large codebases: scratchpad files, subagent delegation, compaction, summaries (overlaps ccdv-f 6.1) | 05 |
| 5.5 | Design human review: stratified sampling, per-category accuracy, confidence calibrated on labeled data | 07, 08 |
| 5.6 | Preserve provenance: map claims to sources, keep dates, flag conflicting sources (overlaps ccdv-f 6.4) | 03, 08 |

## Wrong-answer patterns (anti-patterns)

Each of these is the "tempting but wrong" option in many questions. The skills tag mistakes with these IDs.

| Tag | Anti-pattern | Better choice |
|---|---|---|
| AP01 | Ending the loop by parsing text ("I'm done") | Check `stop_reason` |
| AP02 | An iteration cap as the main stopping mechanism | `stop_reason`, with a cap only as a safety net |
| AP03 | Enforcing critical business rules through the prompt | Hooks or code-level prerequisites |
| AP04 | Escalating based on the model's self-reported confidence | Explicit, checkable escalation criteria |
| AP05 | Escalating based on customer sentiment | Escalate on complexity, policy or explicit request |
| AP06 | Generic error messages | Structured errors with category and retryability |
| AP07 | Silently returning empty results on failure | Distinguish "failed" from "no results" |
| AP08 | Too many tools on one agent | About 4–5 tools per agent; specialized subagents |
| AP09 | Self-review in the same session | An independent reviewer instance |
| AP10 | Aggregate accuracy hiding per-category failures | Per-category metrics, stratified sampling |
| AP11 | Assuming subagents share the coordinator's context | Pass the context explicitly in the subagent prompt |
| AP12 | Reading every file up front | Grep or Glob for entry points, then follow references |
| AP13 | Treating a schema-valid output as correct | Semantic validation in code |
| AP14 | Batch API for latency-sensitive work | Synchronous calls; batch for offline bulk |

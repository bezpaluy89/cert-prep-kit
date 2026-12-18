# CCDV-F blueprint (own-words summary)

This summary follows the official exam guide v1.1, effective 2026-12-07. Objectives are paraphrased, and the IDs are this kit's own numbering (domain.skill in guide order). The guide in `resources.md` is authoritative.

`(overlaps ccar-f X)` marks objectives that CCAR-F also tests. Studying them here shortens the CCAR-F plan later.

## Item style

There is no scenario bank. Most items give an artifact to read (a trace, an error body, a request, usage data, a config) and ask for the change that fixes the **cause**. Some items ask for more than one answer, and say how many.

## D1 Agents and Workflows (17%)

| ID | Objective | Lab |
|---|---|---|
| 1.1 | Choose a workflow or an agent for given requirements, error tolerance and audit needs. Pick the orchestrator and subagent split, and the runtime: a self-hosted harness or a managed sandboxed runtime (Managed Agents). (overlaps ccar-f 1.2, 1.6) | 05 |
| 1.2 | Build and fix Agent SDK agent definitions, custom loops and hooks, so that required actions run deterministically instead of at the model's discretion. (overlaps ccar-f 1.4, 1.5) | 02, 03, 05 |
| 1.3 | Diagnose a misbehaving agent from a trace: loop termination, subagent isolation, memory or context-window handling. Pick the missing pattern. (overlaps ccar-f 1.1, 1.3) | 02, 05 |

## D2 Applications and Integration (20%)

| ID | Objective | Lab |
|---|---|---|
| 2.1 | Use Messages API mechanics correctly: message structure, tool use, streaming, vision, thinking, prompt caching, structured output, stop reasons. Choose realtime or batch. (overlaps ccar-f 4.3, 4.5) | 01, 02, 08 |
| 2.2 | Judge application boundaries: how Claude reads instructions on each surface, what content crosses the boundary, and whether schema and session decisions meet the requirements. | 06, 09 |
| 2.3 | Work out the right configuration from its artifacts (CLAUDE.md, settings.json, model version pinning, prompt versioning, plugin dependencies, CI), and how a change affects each environment. (overlaps ccar-f 3.1, 3.6) | 10 |
| 2.4 | Debug failing integration code from its error output: streaming terminal events, retries and fallbacks that don't tell error classes apart (429 rate limit, 529 overloaded, 400 invalid request, timeouts), and broken Files API ingestion. | 01 |

## D3 Claude Code (8%)

| ID | Objective | Lab |
|---|---|---|
| 3.1 | Operate Claude Code across CLI, desktop, IDE, web and mobile: sessions, CLAUDE.md hierarchy and precedence, settings.json, permission modes, headless and streaming modes, built-in commands. (overlaps ccar-f 1.7, 3.1, 3.4) | 10 |
| 3.2 | Pick the extension mechanism that fits a team workflow (Skill, plugin, rules file, hook, subagent, slash command), then write and package it for distribution. (overlaps ccar-f 3.2, 3.3) | 10 |

## D4 Eval, Testing, and Debugging (10%)

| ID | Objective | Lab |
|---|---|---|
| 4.1 | Build an evaluation for a stated quality goal: an LLM-as-judge calibrated against human labels, golden sets, regression tests, behavioral checks, defensible metrics. | 07 |
| 4.2 | Diagnose a failure mode from a trace (hallucination, refusal, under-acting, context loss, format drift, inconsistency). Locate it in the integration or in the model output, and fix the cause rather than the symptom. | 07, 01 |

## D5 Model Selection and Optimization (12%)

| ID | Objective | Lab |
|---|---|---|
| 5.1 | Explain and control behavior through generation mechanics: tokens, context windows, sampling and non-determinism, adaptive thinking, effort levels. | 01, 08 |
| 5.2 | Choose a model tier on quality, latency and cost against binding constraints. Plan for behavior changes across model releases with regression evals. | 07, 08 |
| 5.3 | Find the dominant cost driver in usage data and pick the fix: prompt caching (single, layered and rolling breakpoints), batch processing, or token budgets. Estimate the impact. | 08 |

## D6 Prompt and Context Engineering (15%)

| ID | Objective | Lab |
|---|---|---|
| 6.1 | Fix context bloat or drift in long sessions: compaction, tool-output pruning, subagent isolation, or a fresh session. (overlaps ccar-f 5.1, 5.4) | 05, 08 |
| 6.2 | Revise a prompt to close a gap that regression evals exposed: instruction clarity, system vs user placement, zero-, one- or few-shot examples, output constraints, input sanitization. Keep it closed. (overlaps ccar-f 4.1, 4.2) | 07 |
| 6.3 | Protect downstream code with structured outputs, strict schemas, response validation, and defensive parsing of free-text fallbacks. (overlaps ccar-f 4.3, 4.4) | 06 |
| 6.4 | Ground answers in supplied documents with citations, and return "not found" when they lack the answer. Decide between full context and retrieval by corpus size, cost and freshness. (overlaps ccar-f 5.6) | 06 |

## D7 Security and Safety (8%)

| ID | Objective | Lab |
|---|---|---|
| 7.1 | Assess the prompt-injection and jailbreak exposure of an agent that reads untrusted content. Choose layered mitigations that stop leaks and unintended actions without breaking the agent. | 09 |
| 7.2 | Layer guardrails, apply least privilege, and use hooks as deterministic enforcement, so that destructive actions can't run even under adversarial instructions. (overlaps ccar-f 1.4, 1.5) | 03, 09 |
| 7.3 | Handle API keys correctly: a server-side proxy instead of client embedding, workspace-scoped vs admin keys, separate environments, rotation, access monitoring. | 09 |

## D8 Tools and MCP (10%)

| ID | Objective | Lab |
|---|---|---|
| 8.1 | Implement a tool: schema, a description that drives correct calls, response shaping (minimal and actionable), error handling, execution side, approval pattern, and the overall tool set. (overlaps ccar-f 2.1, 2.2, 2.3) | 02, 04 |
| 8.2 | Build, deploy and integrate an MCP server with resources, tools and prompts. Choose the transport (stdio or HTTP) and authentication. (overlaps ccar-f 2.4) | 04 |
| 8.3 | Choose between built-in tools, custom tools, Skills and MCP servers by where the capability lives, who maintains it, and how Claude finds and calls it. | 04, 10 |

## Wrong-answer patterns (anti-patterns)

AP01–AP14 mean the same as in `certs/ccar-f/blueprint.md`, so mistakes carry over between the two certs. AP15 onwards are specific to this exam.

| Tag | Anti-pattern | Better choice |
|---|---|---|
| AP01 | Ending a loop by parsing text | Check the stop reason |
| AP02 | An iteration cap as the main stopping mechanism | Stop reason first; a cap only as a safety net |
| AP03 | Enforcing critical rules through the prompt | Hooks or code-level gates |
| AP04 | Acting on the model's self-reported confidence | Explicit, checkable criteria |
| AP06 | Generic error messages | Structured errors with category and retryability |
| AP07 | Returning empty results on failure | Tell "failed" apart from "no results" |
| AP08 | Too many tools on one agent | A focused tool set, tool search, or subagents |
| AP09 | Self-review in the same session | An independent reviewer or judge |
| AP10 | Aggregate metrics hiding per-category failures | Per-slice metrics |
| AP11 | Assuming subagents share context | Pass context explicitly |
| AP13 | Treating schema-valid output as correct | Semantic validation in code |
| AP14 | Batch for latency-sensitive work | Realtime for interactive paths; batch for bulk |
| AP15 | Treating `content_block_stop` as the end of a streamed message, or ignoring the stop reason | `message_stop` is terminal; read the stop reason from `message_delta` |
| AP16 | One retry policy for every error | Retry 429, 529 and timeouts with backoff; fix the request on 400; honor `retry-after` |
| AP17 | A cache breakpoint after volatile content, or a silent invalidator in the prefix | Layer breakpoints by how often content changes; keep the prefix byte-stable |
| AP18 | Downgrading the model tier when the real cost driver is elsewhere | Find the driver in usage data first |
| AP19 | Trusting an LLM judge that was never calibrated | Measure the judge's agreement with human labels |
| AP20 | Fixing the symptom: raising `max_tokens`, retrying, a bigger model | Find and fix the cause |
| AP21 | Treating instructions inside untrusted content as trusted | Separate data from instructions; least privilege; deterministic gates |
| AP22 | An API key in the client, or one admin key everywhere | A server-side proxy; workspace-scoped keys per environment; rotation |
| AP23 | Adding a tool to work around a bad description | Fix the description, schema and error message |
| AP24 | Answering from model knowledge when the documents don't contain the answer | Ground with citations; return "not found" |

# CCDV-F plan: 8 weeks plus a buffer week

**Assumptions:**
- 1–1.5 hours a day, 6 days a week.
- Go is the main language. Claude Code is used daily, but there's no Claude API, Agent SDK or MCP experience yet.
- Week 1 builds the API foundations.
- Domains are ordered by weight and dependency: D2 (API mechanics) comes first, because everything else uses it.
- D3 (Claude Code) is light, since it's used daily.

**First task, before anything else:** confirm eligibility. Registration requires a Claude Partner Network employer and a company email.

## Daily rhythm

| Minutes | Activity | Command |
|---|---|---|
| 5–10 | Re-test due mistakes (spaced repetition) | `/cert-quiz due`, which `/cert-study next` also starts with |
| 15 | Lesson on today's objective | `/cert-study next` |
| 35–40 | Lab work | (in `labs/`) |
| 15 | 8–10 questions; every miss gets a detailed breakdown | `/cert-quiz <objective>` or `/cert-quiz weak` |

**How mistakes come back:**
- Every missed or guessed question gets a full breakdown and a variant question.
- The miss is re-tested with a *new* question after 1, 3, 7 and 14 days, and goes back to day 1 if missed again.
- Saturday's `/cert-review` targets the misconceptions that keep coming back.

**Sunday (optional, 30–45 min): mistake clinic.** Run `/cert-quiz due`, then `/cert-review` on the week's domain, then `/cert-progress`.

## Week 1 (Dec 21–27): foundations and baseline

| Day | Task |
|---|---|
| Mon | **Check eligibility** (see above). Skim the official guide v1.1 (`data/ccdv-f/private/`). Do [lab 00](../ccar-f/labs/00-setup/README.md): API access and a first Go request. |
| Tue | Anthropic Academy, "Building with the Claude API": messages, roles, system prompts. |
| Wed | Same course: tool use basics. In Go, look at the raw `tool_use` and `tool_result` blocks. |
| Thu | Same course: streaming, and the event types in the docs. |
| Fri | Anthropic Academy, "Introduction to Model Context Protocol". |
| Sat | **Baseline:** `/cert-quiz` with 30 questions across all domains. Don't study for it. The result decides where extra time goes. |

## Week 2 (Dec 28–Jan 3): D2, API mechanics and resilience (lighter holiday week)

| Day | Task |
|---|---|
| Mon | 2.1 lesson. Start [lab 01](labs/01-streaming-resilience/README.md): a streaming client with correct terminal events. |
| Tue | 2.4 lesson. Lab 01: an error-class matrix and the retry policy. |
| Wed | Lab 01: Files API ingestion of a PDF and an image. |
| Thu | Holiday, or catch up. |
| Fri | Holiday, or catch up. |
| Sat | `/cert-quiz D2`, then `/cert-review D2`. |

## Week 3 (Jan 4–10): D1 and D8, agents and tools

| Day | Task |
|---|---|
| Mon | 1.3 and 8.1 lessons. Do [lab 02](labs/README.md#lab-02-tool-loop): the hand-written tool loop. |
| Tue | Lab 02: response shaping, structured tool errors, approval gate. |
| Wed | 1.2 and 7.2 lessons. Do [lab 03](labs/README.md#lab-03-hooks-and-least-privilege): hooks and least privilege. |
| Thu | 1.1 lesson. Start [lab 05](labs/README.md#lab-05-agent-sdk-and-runtime-choice): the Agent SDK in TypeScript. |
| Fri | Lab 05: subagent isolation, hooks; write a one-page runtime decision (self-hosted vs Managed Agents). |
| Sat | `/cert-quiz D1` and `/cert-quiz D8`, then `/cert-review D1`. |

## Week 4 (Jan 11–17): D8 MCP and D7 security

| Day | Task |
|---|---|
| Mon | 8.2 lesson. Do [lab 04](labs/README.md#lab-04-mcp-server): a Go MCP server over stdio. |
| Tue | Lab 04: the HTTP transport with authentication; resources and prompts. |
| Wed | 8.3 lesson: built-in tools vs custom tools vs Skills vs MCP. Write the decision table. |
| Thu | 7.1 lesson. Start [lab 09](labs/09-security/README.md): an injection test set. |
| Fri | 7.3 lesson. Lab 09: a Go key proxy, workspace-scoped keys, rotation. |
| Sat | `/cert-quiz D7` and `/cert-quiz D8`, then `/cert-review D7`. |

## Week 5 (Jan 18–24): D6, prompts, context and grounding

| Day | Task |
|---|---|
| Mon | 6.3 lesson. Start [lab 06](labs/06-grounding-structured/README.md): structured outputs and defensive parsing. |
| Tue | 6.4 lesson. Lab 06: citations, "not found", full context vs retrieval. |
| Wed | 2.2 lesson: application boundaries, surfaces, session decisions. |
| Thu | 6.1 lesson: context bloat and drift (compaction, pruning, isolation, fresh session). |
| Fri | 6.2 lesson: prompt revision (it's practiced in lab 07). |
| Sat | `/cert-quiz D6` (20 questions), then `/cert-review D6`. |

## Week 6 (Jan 25–31): D4 evals and D5 models and cost

| Day | Task |
|---|---|
| Mon | 4.1 lesson. Start [lab 07](labs/07-evals/README.md): a golden set and a regression eval. |
| Tue | Lab 07: an LLM judge calibrated against your own labels. |
| Wed | 4.2 and 6.2 lessons. Lab 07: diagnose 5 failing traces, revise the prompt, re-run the eval. |
| Thu | 5.1 and 5.3 lessons. Do [lab 08](labs/08-cost/README.md): a usage analysis and layered cache breakpoints. |
| Fri | 5.2 lesson. Lab 08: tiers and effort levels compared on your eval; batch for the bulk path. |
| Sat | `/cert-quiz D4` and `/cert-quiz D5`, then `/cert-review D5`. |

## Week 7 (Feb 1–7): D3, the capstone and the first mock

| Day | Task |
|---|---|
| Mon | 3.1 and 2.3 lessons. Do [lab 10](labs/README.md#lab-10-claude-code-operation-and-extension): settings precedence, permission modes, headless mode. |
| Tue | 3.2 lesson. Lab 10: package a skill and a hook as a plugin. |
| Wed | Start the [capstone (lab 11)](labs/11-capstone/README.md). |
| Thu | Capstone, continued. |
| Fri | Capstone: run its eval, and fix what fails. |
| Sat | **Mock 1:** `/cert-quiz mock`, 70 questions in 120 minutes. Then a breakdown of every miss. |

## Week 8 (Feb 8–14): close the gaps

| Day | Task |
|---|---|
| Mon | Clear every overdue item with `/cert-quiz due`. Then `/cert-review all`: choose the 3 weakest objectives and the stubborn misconceptions. |
| Tue | Redo the weakest lab parts, then `/cert-quiz weak`. |
| Wed | Same, for the next weak area. |
| Thu | Work through the official guide's 3 sample items, then one community practice set. Tell `/cert-quiz` about your misses (the gist in your own words). |
| Fri | `/cert-quiz weak` (20 questions). |
| Sat | **Mock 2:** `/cert-quiz mock`, with a breakdown of every miss. Compare with mock 1 in `/cert-progress`. |

## Week 9 (Feb 15–21): buffer and booking

- Ready? Book the exam for the following week. Keep doing `/cert-quiz due` daily, re-read `cheatsheet.md`, and do light quizzes only.
- Not ready? Run one more gap cycle (week 8 again), then book.

## Readiness criteria (book when all are true)

- [ ] Every objective in `progress.md` is `done`, with confidence 4 or higher.
- [ ] Two mocks scored 80% raw or more, and no domain fell below 70%.
- [ ] The capstone (lab 11) meets its acceptance criteria.
- [ ] No anti-pattern tag has come up 3 or more times in the last 2 weeks.
- [ ] No overdue entries in `mistakes.md`, and no entry from before week 7 is still in box 1.
- [ ] Eligibility is confirmed and the guide version has been re-checked.

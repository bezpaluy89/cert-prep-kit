# CCAR-F plan: 8 weeks plus a buffer week (shorter after CCDV-F)

**Order:** this is the second cert in the roadmap, after CCDV-F. The weeks have no fixed dates. Set them when you start, and `/cert-study next` counts from the start date in `data/ccar-f/progress.md`.

**After passing CCDV-F:** task statements marked `(overlaps ccdv-f …)` in `blueprint.md` need only a 5-minute review plus `/cert-quiz <id>`. If the quiz scores 80% or more, mark them `done`. That frees most of weeks 1, 4 and 6. Spend the time on what is new for an architect:
- multi-agent design (1.2, 1.3, 1.6);
- escalation and reliability (5.2, 5.3, 5.5);
- the scenario-based question style.

A realistic length after CCDV-F is 4–5 weeks.

**Assumptions:**
- 1–1.5 hours a day, 6 days a week.
- No prior Claude API, Agent SDK or MCP experience, so week 1 builds the foundations. If CCDV-F is done first, keep only the eligibility check and the baseline quiz from week 1.
- The domain order follows the exam weights and dependencies: D1 is the heaviest, and D2 and D5 build on it.

## Daily rhythm

| Minutes | Activity | Command |
|---|---|---|
| 5–10 | Re-test mistakes that are due (spaced repetition) | `/cert-quiz due`, which `/cert-study next` also starts with |
| 15 | Lesson on today's task statement | `/cert-study next` |
| 35–40 | Lab work | (in `labs/`) |
| 15 | 8–10 questions; every miss gets a detailed breakdown | `/cert-quiz <task-id>` or `/cert-quiz weak` |

**How mistakes come back:**
- Every missed or guessed question gets a full breakdown: why you picked it, the misconception behind it, the clue in the scenario, and all four options compared. A new variant question follows right away.
- The miss is logged in `mistakes.md` and re-tested with a *new* question after 1, 3, 7 and 14 days. A miss at any point sends it back to day 1.
- Saturday's `/cert-review <domain>` finds misconceptions that keep coming back and drills them.
- Week 8 is reserved for the stubborn ones.

**Sunday (optional, 30–45 min): mistake clinic.**
1. `/cert-quiz due`
2. `/cert-review` on the week's domain
3. Read your `cheatsheet.md`

## Week 1: foundations and baseline

| Day | Task |
|---|---|
| Mon | **Check eligibility.** Find out whether your employer is in the Claude Partner Network and whether you can sign in to Partner Academy with your work email. Download the official exam guide and compare it with `blueprint.md`. |
| Tue | Do [labs/00-setup](labs/00-setup/README.md): API access, first request, reading `stop_reason` and `usage`. |
| Wed | Anthropic Academy, "Building with the Claude API": messages, system prompts, tool use basics. |
| Thu | Same course, continued. Make one tool call by hand and look at the raw `tool_use` and `tool_result` blocks. |
| Fri | Anthropic Academy, "Introduction to Model Context Protocol". |
| Sat | **Baseline:** `/cert-quiz` with 30 questions across all domains. Don't study for it. The result decides where extra time goes. |

## Week 2: D1, the agentic loop and enforcement

| Day | Task |
|---|---|
| Mon | 1.1 lesson. Start [labs/01-agentic-loop](labs/01-agentic-loop/README.md). |
| Tue | Finish lab 01: the loop handles `end_turn`, `tool_use`, `max_tokens` and `refusal`. |
| Wed | 1.4 lesson. In lab 01, add a code-level prerequisite (no refund before identity is verified) and a structured handoff. |
| Thu | 1.4 continued: test the structured handoff with 3 escalation cases. |
| Fri | `/cert-quiz 1.1` and `/cert-quiz 1.4`. |
| Sat | 1.5 lesson. Do [labs/02-hooks-enforcement](labs/02-hooks-enforcement/README.md). Then `/cert-quiz D1`. |

## Week 3: D1, multi-agent systems and sessions

| Day | Task |
|---|---|
| Mon | 1.2 lesson. Read the Agent SDK overview and subagents docs. |
| Tue | 1.3 lesson. Start [labs/03-multi-agent-research](labs/03-multi-agent-research/README.md). |
| Wed | Lab 03: run subagents in parallel, and pass context explicitly. |
| Thu | 1.6 lesson. In lab 03, add a coverage check and handle a failing subagent. |
| Fri | 1.7 lesson. Experiment with resume, fork, and starting fresh with a summary. |
| Sat | `/cert-quiz D1` (20 questions), then `/cert-review D1`. |

## Week 4: D2, tools and MCP

| Day | Task |
|---|---|
| Mon | 2.1 lesson. Rewrite the tool descriptions in lab 01 and see how tool selection changes. |
| Tue | 2.2 lesson. Start [labs/04-mcp-server](labs/04-mcp-server/README.md) with structured errors. |
| Wed | 2.4 lesson. Connect the server to Claude Code through `.mcp.json`, passing the secret through env expansion. |
| Thu | 2.3 lesson: how many tools per agent, and `tool_choice` modes on current models. |
| Fri | 2.5 lesson: built-in tools and incremental codebase exploration. |
| Sat | `/cert-quiz D2` (20 questions), then `/cert-review D2`. |

## Week 5: D3, Claude Code

| Day | Task |
|---|---|
| Mon | 3.1 lesson. Start [labs/05-claude-code-config](labs/05-claude-code-config/README.md) on one of your own repos. |
| Tue | 3.2 and 3.3 lessons. Build a skill, a command and a path-specific rule. |
| Wed | 3.4 and 3.5 lessons. Do one task in plan mode and one directly, and compare. |
| Thu | 3.6 lesson. Start [labs/06-ci-review](labs/06-ci-review/README.md). |
| Fri | Lab 06: JSON output, an independent reviewer, a per-file pass, then a cross-file pass. |
| Sat | `/cert-quiz D3` (20 questions), then `/cert-review D3`. |

## Week 6: D4, prompts and structured output

| Day | Task |
|---|---|
| Mon | 4.1 and 4.2 lessons. Start [labs/07-structured-extraction](labs/07-structured-extraction/README.md). |
| Tue | 4.3 lesson: schema design with nullable fields and "unclear" values. |
| Wed | 4.4 lesson: the validation-retry loop. |
| Thu | 4.5 lesson: run the extraction through the Message Batches API. |
| Fri | 4.6 lesson: multi-pass review (connects to lab 06). |
| Sat | `/cert-quiz D4` (20 questions), then `/cert-review D4`. |

## Week 7: D5, context and reliability, plus the first mock

| Day | Task |
|---|---|
| Mon | 5.1 and 5.2 lessons. Start [labs/08-context-reliability](labs/08-context-reliability/README.md). |
| Tue | 5.3 lesson: error propagation (reuse lab 03). |
| Wed | 5.4 lesson: large-codebase context (reuse lab 05). |
| Thu | 5.5 and 5.6 lessons: human review design and provenance. |
| Fri | `/cert-quiz D5` (20 questions). |
| Sat | **Mock 1:** `/cert-quiz mock`, 60 questions in 120 minutes, in one sitting. Afterwards, a detailed breakdown of every miss (the rest go into the due queue). |

## Week 8: close the gaps

| Day | Task |
|---|---|
| Mon | Clear every overdue item with `/cert-quiz due`. Then `/cert-review all`: choose the 3 weakest task statements and the stubborn misconceptions. |
| Tue | Redo the weakest lab parts, then `/cert-quiz weak`. |
| Wed | Same, for the next weak area. |
| Thu | Community simulator, one timed run. It gives you a second, independent question style. Tell `/cert-quiz` about your misses there (the gist in your own words), so they go into the due queue too. |
| Fri | `/cert-quiz weak` (20 questions). |
| Sat | **Mock 2:** `/cert-quiz mock`, with a breakdown of every miss. Compare per-domain results with mock 1. |

## Week 9: buffer and booking

- Ready? Book the exam for the following week. Keep doing `/cert-quiz due` daily, re-read `cheatsheet.md`, and do light quizzes only.
- Not ready? Run one more gap cycle (week 8 again), then book.

## Readiness criteria (book when all are true)

- [ ] Every task statement in `progress.md` is `done`, with confidence 4 or higher.
- [ ] Two mocks scored 80% raw or more, and no domain fell below 70%.
- [ ] Every lab's acceptance criteria are met.
- [ ] No anti-pattern tag in `mistakes.md` has come up 3 or more times in the last 2 weeks.
- [ ] No overdue entries in `mistakes.md`, and no entry from before week 7 is still in box 1.
- [ ] Eligibility is confirmed and the exam guide version has been re-checked.

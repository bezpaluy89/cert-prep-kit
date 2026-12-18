# How to use the kit

## One-time setup

1. Install [Claude Code](https://code.claude.com/docs) and clone the repo.
2. Open `profile.md` and set:
   - your explanation language and time budget;
   - your background and lab language;
   - the roadmap, and `active_cert`.
3. Start Claude Code in the repo root: `cd cert-prep-kit && claude`. The skills in `.claude/skills/` and the rules in `CLAUDE.md` load automatically. Type `/` to see `cert-setup`, `cert-study`, `cert-quiz` and `cert-review`.
4. For CCAR-F, do lab 00 (API access) on the first study day.

## The daily loop

```
/cert-study next          # due mistakes first, then today's lesson from plan.md
   … work on the lab …
/cert-study review certs/ccar-f/labs/01-agentic-loop    # when a lab part is done
/cert-quiz 1.1            # 5 questions on today's objective
```

That's the whole day. `/cert-study next` knows the date and the plan. If you fall behind, it says so and picks up from the first unfinished objective.

### Answering questions

Reply with the letter and how sure you were: `B`, `B, unsure` or `C, guessed`.
- **Correct and sure:** a short confirmation.
- **Wrong, unsure or guessed:** a full breakdown. First you're asked why you picked it. Then you get:
  - the clue in the scenario that decides it;
  - the correct reasoning;
  - all four options compared;
  - the misconception and a rule to remember.

  A fresh variant question follows to check it stuck.

## How mistakes come back

Every miss is logged in `certs/<id>/mistakes.md` and scheduled:

| After | If you get the re-test right | If you get it wrong |
|---|---|---|
| 1 day | moves to 3 days | back to 1 day |
| 3 days | moves to 7 days | back to 1 day |
| 7 days | moves to 14 days | back to 1 day |
| 14 days | resolved | back to 1 day |

Re-tests always use a **new** question on the same pattern, so you can't pass by remembering the answer letter. `/cert-study next` runs due items before the lesson, and `/cert-quiz due` runs them on their own.

## Weekly

| When | Command | What you get |
|---|---|---|
| Saturday | `/cert-quiz D<n> 20` then `/cert-review D<n>` | Domain check: recurring misconceptions, 5 drills, and an updated `cheatsheet.md` |
| Sunday (optional) | `/cert-quiz due`, `/cert-review` | Mistake clinic |
| Week 7 and 8 | `/cert-quiz mock` | A timed 60-question simulation, then a breakdown of every miss |
| Before booking | `/cert-review all` | Readiness verdict against the criteria in `plan.md` |

## All commands

| Command | Use it for |
|---|---|
| `/cert-study next` | Today's task from the plan |
| `/cert-study 2.2` | A specific objective |
| `/cert-study lab 04` | Starting a lab: goal, first step, docs |
| `/cert-study review <path>` | Review of your lab code against its acceptance criteria |
| `/cert-quiz` | 10 questions across all domains, weighted |
| `/cert-quiz due` | Re-testing due mistakes |
| `/cert-quiz weak` | Your weakest objectives and patterns from the last 14 days |
| `/cert-quiz D3 15` | 15 questions on domain 3 |
| `/cert-quiz S5` | Questions from one exam scenario |
| `/cert-quiz mock` | A full timed exam simulation |
| `/cert-review D1` | A recap of one domain |
| `/cert-review all` | A recap of everything, plus the readiness verdict |
| `/cert-setup ccdv-f <guide-url>` | Adding the next certification |

Any command takes a cert ID first to target a cert other than the active one: `/cert-quiz ccdv-f due`.

## Moving to the next certification

1. When you pass, ask `/cert-review all` to record it, or update the roadmap in `profile.md` yourself.
2. Download the next exam's official guide.
3. Run `/cert-setup <id> <path-or-url>`. It:
   - builds `certs/<id>/`;
   - marks objectives that overlap with certs you've already done, and shortens the plan for them;
   - carries your recurring misconceptions over as known risks.
4. Set `active_cert: <id>` in `profile.md`, then `/cert-study next`.

## Tips

- Don't skip due reviews for long. They are what turns a mistake into a rule you apply without thinking.
- Write the code for the labs yourself. Ask for hints with `/cert-study lab <NN>`. Solutions come only on request, after a real attempt.
- Labs call a paid API. Each lab is designed to stay cheap, but watch the token usage printed in the output.
- Everything the skills know about your progress is in plain Markdown under `certs/<id>/`. Commit it regularly, so your history is versioned.

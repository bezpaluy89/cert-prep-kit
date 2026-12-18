# How to use the kit

## One-time setup

1. Install [Claude Code](https://code.claude.com/docs) and Go 1.24 or newer, then clone the repo.
2. Create the private state folder `data/`. It is a separate git repository, ignored by the kit:

   ```bash
   cd cert-prep-kit
   mkdir data && git -C data init
   cp profile.example.md data/profile.md
   ```

   If you already have a data repository (for example on another machine), clone it instead: `git clone <your-private-repo> data`.
3. Open `data/profile.md` and set:
   - your explanation language and time budget;
   - your background and lab language;
   - the roadmap, and `active_cert`.
4. Start Claude Code in the repo root: `claude`. The skills in `.claude/skills/` and the rules in `CLAUDE.md` load automatically. Type `/` to see `cert-setup`, `cert-study`, `cert-quiz`, `cert-review` and `cert-progress`.
5. On the first study day, do lab 00 (API access). Both Anthropic certs start with it.

The first session for a cert creates its state folder, `data/<id>/`, from `certs/_template/state/`.

## The daily loop

```
/cert-study next          # due mistakes first, then today's lesson from plan.md
   … work on the lab …
/cert-study review certs/ccdv-f/labs/01-streaming-resilience    # when a lab part is done
/cert-quiz 2.1            # 5 questions on today's objective
```

That's the whole day. `/cert-study next` knows the date and the plan. If you fall behind, it says so and picks up from the first unfinished objective.

At the end of every session the skill commits your state in `data/` locally. Nothing is pushed until you run `/cert-progress sync`.

### Answering questions

Reply with the letter and how sure you were: `B`, `B, unsure` or `C, guessed`. For a multiple-response item ("Select TWO."), give all letters: `A, D, unsure`.
- **Correct and sure:** a short confirmation.
- **Wrong, unsure or guessed:** a full breakdown. First you're asked why you picked it. Then you get:
  - the clue in the scenario that decides it;
  - the correct reasoning;
  - all options compared;
  - the misconception and a rule to remember.

  A fresh variant question follows to check it stuck.

Your confidence matters: the dashboard compares "sure" answers with how often they were actually right, which shows blind spots.

## How mistakes come back

Every miss is logged in `data/<id>/mistakes.md` and scheduled:

| After | If you get the re-test right | If you get it wrong |
|---|---|---|
| 1 day | moves to 3 days | back to 1 day |
| 3 days | moves to 7 days | back to 1 day |
| 7 days | moves to 14 days | back to 1 day |
| 14 days | resolved | back to 1 day |

Re-tests always use a **new** question on the same pattern, so you can't pass by remembering the answer letter. `/cert-study next` runs due items before the lesson, and `/cert-quiz due` runs them on their own.

## Tracking progress

| Command | What you get |
|---|---|
| `/cert-progress` | A text report, where you stand against the plan, and the three things worth your attention |
| `/cert-progress html` | The dashboard in the browser: domains against the 80% target, the weekly trend, the mistake queue, calibration, mocks |
| `/cert-progress sync` | Commits and pushes `data/` to your private repository. The first time, it offers to create one |

The same report runs without Claude Code:

```bash
go run ./cmd/progress                   # active cert
go run ./cmd/progress -cert ccar-f      # another cert
go run ./cmd/progress -html -open       # writes data/<id>/dashboard.html
```

## Weekly

| When | Command | What you get |
|---|---|---|
| Saturday | `/cert-quiz D<n> 20` then `/cert-review D<n>` | Domain check: recurring misconceptions, 5 drills, and an updated `cheatsheet.md` |
| Saturday | `/cert-progress sync` | A backup of the week's history |
| Sunday (optional) | `/cert-quiz due`, `/cert-review` | Mistake clinic |
| The last two weeks of the plan | `/cert-quiz mock` | A timed full-length simulation, then a breakdown of every miss |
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
| `/cert-quiz S5` | Questions from one exam scenario (CCAR-F) |
| `/cert-quiz mock` | A full timed exam simulation |
| `/cert-review D1` | A recap of one domain |
| `/cert-review all` | A recap of everything, plus the readiness verdict |
| `/cert-progress [html \| sync]` | Progress report, dashboard, or push of your data |
| `/cert-setup <id> <guide-url>` | Adding the next certification |

Any command takes a cert ID first to target a cert other than the active one: `/cert-quiz ccar-f due`.

## Moving to the next certification

1. When you pass, ask `/cert-review all` to record it, or update the roadmap in `data/profile.md` yourself.
2. If the next cert has no folder in `certs/` yet, download its official guide and run `/cert-setup <id> <path-or-url>`. It:
   - builds `certs/<id>/` and the state folder `data/<id>/`;
   - saves your copy of the guide in `data/<id>/private/`;
   - marks objectives that overlap with certs you've already done, and shortens the plan for them;
   - carries your recurring misconceptions over as known risks.
3. Set `active_cert: <id>` in `data/profile.md`, then `/cert-study next`.

CCAR-F is already set up, with its overlaps with CCDV-F marked.

## Tips

- Don't skip due reviews for long. They are what turns a mistake into a rule you apply without thinking.
- Write the code for the labs yourself. Ask for hints with `/cert-study lab <NN>`. Solutions come only on request, after a real attempt.
- Labs call a paid API. Each lab is designed to stay cheap, but watch the token usage printed in the output.
- Everything the skills know about your progress is plain Markdown and JSON Lines under `data/`. You can read and edit it by hand. If the report then fails, it names the file and line to fix.
- Keep the data repository private. It holds your history and personal copies of exam guides.

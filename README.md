# cert-prep-kit

A reusable, self-paced kit for preparing for certification exams with [Claude Code](https://code.claude.com/docs) skills.

The skills don't depend on any particular exam. Each certification lives in its own folder (`certs/<id>/`) with a blueprint, plan, progress and mistake log, and the skills work on whichever cert is active. The first worked example is **Claude Certified Architect – Foundations (CCAR-F)**: an 8-week plan and 9 hands-on labs, mostly in Go.

| Skill | What it does |
|---|---|
| `/cert-setup <id> [guide]` | Creates `certs/<id>/` from the official exam guide: facts, own-words blueprint, plan, progress table. Reuses what you learned for related certs. |
| `/cert-study [id] [objective \| next \| lab NN \| review path]` | Runs a ~15-minute lesson framed as tradeoffs, hands out the matching lab and reviews your code against its acceptance criteria. |
| `/cert-quiz [id] [due \| domain \| objective \| scenario \| weak \| mock]` | Asks original scenario-based questions one at a time. Every miss gets a detailed breakdown and goes into a spaced-repetition queue. `due` re-tests the queue with new questions, and `mock` runs a timed full-length simulation. |
| `/cert-review [id] [domain \| all]` | Finds misconceptions that keep coming back and gives drills, a personal cheat sheet and a readiness verdict against the plan's criteria. |

> Unofficial. Not affiliated with or endorsed by any certification vendor, and it contains no real exam questions. See [NOTICE.md](NOTICE.md).

## Layout

```
profile.md                 learner profile, roadmap of certs, active_cert
docs/usage.md              how to use the skills day to day
CLAUDE.md                  shared rules for all skills
.claude/skills/            cert-setup, cert-study, cert-quiz, cert-review
certs/
  _template/               blank cert folder used by /cert-setup
  ccar-f/                  Claude Certified Architect – Foundations
    cert.md                exam facts, domains and weights, mock rules
    blueprint.md           domains -> task statements -> labs -> anti-patterns
    plan.md                week-by-week plan and readiness criteria
    progress.md            status and confidence per task statement
    mistakes.md            mistake log with spaced-repetition schedule
    cheatsheet.md          personal decision rules (created by /cert-review)
    resources.md           official docs first, then courses and community guides
    sessions/              one log file per quiz or mock session
    labs/                  00-setup ... 08-context-reliability
```

## Getting started

1. Install [Claude Code](https://code.claude.com/docs) and clone this repo.
2. Edit `profile.md` with your language, schedule, background and roadmap.
3. Open Claude Code in the repo root.
   - For CCAR-F, start with `/cert-study next`.
   - For another exam, run `/cert-setup <id> <link-to-official-guide>`.

See [docs/usage.md](docs/usage.md) for the daily loop, how mistakes come back, and every command.

To use the kit for your own preparation, fork it, then reset the `progress.md`, `mistakes.md`, `cheatsheet.md` and `sessions/` of the certs you keep.

## A typical day

| Minutes | Activity |
|---|---|
| 5–10 | `/cert-quiz due`: re-test mistakes that are due |
| 15 | `/cert-study next`: lesson |
| 35–40 | Lab or hands-on practice |
| 15 | `/cert-quiz <objective>`: 8–10 questions, with a breakdown for every miss |

## Design choices

- **Judgment over recall.** Scenario-based exams ask for the best of several plausible options. Every explanation covers why the tempting alternatives are wrong, and mistakes are tagged by anti-pattern, so recurring reasoning errors become visible.
- **Mistakes come back until they stick.** Each miss is re-tested with a new question after 1, 3, 7 and 14 days, and goes back to day 1 if missed again.
- **Labs over reading.** For hands-on exams, each objective maps to a lab with acceptance criteria. The skills review your code instead of writing it.
- **Verified facts.** Product details change faster than study guides. The skills check facts against the official docs before teaching them, and fix the blueprint when it has drifted.
- **One profile, many certs.** Progress and mistakes are kept per cert. Overlaps between related certs (for example Foundations, then Professional) shorten the next plan.

## License

Code and skills are under the [MIT](LICENSE) license. Product and exam names are trademarks of their owners.

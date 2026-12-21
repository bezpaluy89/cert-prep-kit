# cert-prep-kit

A reusable, self-paced kit for preparing for certification exams with [Claude Code](https://code.claude.com/docs) skills.

The skills don't depend on any particular exam. Each certification is defined in its own folder (`certs/<id>/`) with a blueprint, a plan and labs, and the skills work on whichever cert is active. Two Anthropic certifications are set up:

| Cert | Plan | Labs |
|---|---|---|
| [Claude Certified Developer – Foundations (CCDV-F)](certs/ccdv-f/cert.md) | 8 weeks plus a buffer week | 12, mostly in Go, half of them built on CCAR-F labs |
| [Claude Certified Architect – Foundations (CCAR-F)](certs/ccar-f/cert.md) | 8 weeks, about 4–5 after CCDV-F | 9, mostly in Go |

| Skill | What it does |
|---|---|
| `/cert-setup <id> [guide]` | Creates `certs/<id>/` from the official exam guide: facts, own-words blueprint, plan. Reuses what you learned for related certs. |
| `/cert-study [id] [objective \| next \| lab NN \| review path]` | Runs a ~15-minute lesson framed as tradeoffs, hands out the matching lab and reviews your code against its acceptance criteria. |
| `/cert-quiz [id] [due \| domain \| objective \| scenario \| weak \| mock]` | Asks original scenario-based questions one at a time. Every miss gets a detailed breakdown and goes into a spaced-repetition queue. `due` re-tests the queue with new questions, and `mock` runs a timed full-length simulation. |
| `/cert-review [id] [domain \| all]` | Finds misconceptions that keep coming back and gives drills, a personal cheat sheet and a readiness verdict against the plan's criteria. |
| `/cert-progress [id] [html \| sync]` | Shows accuracy per domain against its weight, the weekly trend, the mistake queue and where you stand against the plan. `html` opens a dashboard, `sync` pushes your private data. |

> Unofficial. Not affiliated with or endorsed by any certification vendor, and it contains no real exam questions. See [NOTICE.md](NOTICE.md).

## Public definitions, private state

This repository holds only what describes an exam. Everything about the learner lives in `data/`, which this repository ignores. `data/` is its own git repository, meant to be pushed to a **private** remote. It holds:

- progress, mistakes and every answered question;
- your lab code, so a fresh clone of the kit has no solutions in it;
- personal copies of official exam guides, which can't be redistributed.

The skills commit to it locally after each session, and `/cert-progress sync` pushes it.

## Layout

```
profile.example.md         template for data/profile.md
docs/usage.md              how to use the skills day to day
CLAUDE.md                  shared rules for all skills
.claude/skills/            cert-setup, cert-study, cert-quiz, cert-review, cert-progress
cmd/progress/              progress report and HTML dashboard (Go, standard library only)
internal/progress/         parsers and statistics behind it
certs/
  _template/               blank definition files; state/ holds blank state files
  ccdv-f/                  Claude Certified Developer – Foundations
  ccar-f/                  Claude Certified Architect – Foundations
    cert.md                exam facts, domains and weights, mock rules
    blueprint.md           domains -> objectives -> labs -> anti-patterns
    plan.md                week-by-week plan and readiness criteria
    resources.md           official docs first, then courses and community guides
    labs/                  hands-on labs with acceptance criteria
data/                      private, not in this repository
  profile.md               language, schedule, background, roadmap, active_cert
  <id>/
    progress.md            status and confidence per objective, mocks, readiness
    mistakes.md            mistake log with a spaced-repetition schedule
    results.jsonl          one line per answered question
    cheatsheet.md          personal decision rules (created by /cert-review)
    sessions/              one log file per quiz or mock session
  labs/<cert>/             your lab code: a private copy of certs/<cert>/labs
    private/               personal copies of official guides
```

## Getting started

1. Install [Claude Code](https://code.claude.com/docs) and Go 1.24 or newer, then clone this repo.
2. Create the private state folder:

   ```bash
   mkdir data && git -C data init
   cp profile.example.md data/profile.md
   ```

   Edit `data/profile.md` with your language, schedule, background and roadmap. If you already have a data repository, clone it instead: `git clone <your-private-repo> data`.
3. Open Claude Code in the repo root and run `/cert-study next`. For an exam that isn't set up yet, run `/cert-setup <id> <link-to-official-guide>`.

See [docs/usage.md](docs/usage.md) for the daily loop, how mistakes come back, and every command.

## A typical day

| Minutes | Activity |
|---|---|
| 5–10 | `/cert-quiz due`: re-test mistakes that are due |
| 15 | `/cert-study next`: lesson |
| 35–40 | Lab or hands-on practice |
| 15 | `/cert-quiz <objective>`: 8–10 questions, with a breakdown for every miss |

## Progress dashboard

```bash
go run ./cmd/progress                  # text summary for the active cert
go run ./cmd/progress -cert ccar-f     # another cert
go run ./cmd/progress -html -open      # write data/<id>/dashboard.html and open it
```

The dashboard is a single static HTML file with inline SVG charts, in light and dark mode. It shows:
- accuracy per domain against an 80% target;
- the weekly trend;
- the spaced-repetition boxes;
- confidence calibration and mock scores.

Each chart also has a table view.

## Design choices

- **Judgment over recall.** Scenario-based exams ask for the best of several plausible options. Every explanation covers why the tempting alternatives are wrong, and mistakes are tagged by anti-pattern, so recurring reasoning errors become visible.
- **Mistakes come back until they stick.** Each miss is re-tested with a new question after 1, 3, 7 and 14 days, and goes back to day 1 if missed again.
- **Labs over reading.** For hands-on exams, each objective maps to a lab with acceptance criteria. The skills review your code instead of writing it.
- **Verified facts.** Product details change faster than study guides. The skills check facts against the official docs before teaching them, and fix the blueprint when it has drifted.
- **One profile, many certs.** Progress and mistakes are kept per cert. Overlaps between related certs shorten the next plan: CCAR-F marks the objectives already covered by CCDV-F.
- **Data you own.** State is plain Markdown and JSON Lines in a private git repository. Nothing about the learner is published with the kit.

## Development

```bash
go test ./...
```

## License

Code and skills are under the [MIT](LICENSE) license. Product and exam names are trademarks of their owners.

---
name: cert-progress
description: Show study progress for a certification — accuracy per domain against its weight, weekly trend, the mistake queue, mock scores, confidence calibration and where the learner stands against the week-by-week plan. Can open an HTML dashboard and push the private data repository. Use when the learner asks how they are doing, wants the dashboard, or wants to sync their data.
argument-hint: "[cert-id] [html | sync]"
---

# Progress

**Paths.** State is in `data/<id>/` (`progress.md`, `mistakes.md`, `results.jsonl`). Definitions are in `certs/<id>/` (`cert.md`, `blueprint.md`, `plan.md`). The profile is `data/profile.md`. See `CLAUDE.md`.

Follow steps 1–3 of "Before every session" in `CLAUDE.md`. This skill only reads state, except for `sync`.

## Report (no argument)

1. Run the report from the repository root:

   ```bash
   go run ./cmd/progress -cert <id>
   ```

   It prints objectives done, accuracy over 7 days, 30 days and all time, the mistake queue, a per-domain table, mock scores and confidence calibration. If it fails with a parse error, it names the file and line: fix that line (usually a hand-edited entry) and run it again.

2. **Position against the plan.** Read `certs/<id>/plan.md` and today's date. Find the week the plan expects the learner to be in and compare it with the objectives marked done in `progress.md`:
   - on track, ahead, or behind by how many objectives;
   - if behind, what to drop or merge to catch up within the remaining buffer, never by skipping due reviews.

3. **Interpret, briefly.** Don't repeat the numbers the report already shows. Point out at most three things, for example:
   - a heavily weighted domain with low accuracy or few answers;
   - "sure" answers that are often wrong (blind spots);
   - a growing overdue queue;
   - a mock score below the plan's readiness threshold.

4. End with the next command to run, usually `/cert-quiz due` or `/cert-study next`.

## `html`

```bash
go run ./cmd/progress -cert <id> -html -open
```

This writes `data/<id>/dashboard.html` and opens it in the browser. The file stays in the private data repository, so it is never published with the kit. Give the path in the reply, then add the same short interpretation as in the report.

## `sync`

Push the private data repository, so the history is backed up and available on another machine.

1. Commit anything pending: `git -C data add -A`, then `git -C data commit -m "sync YYYY-MM-DD"` if there is something to commit.
2. Check for a remote: `git -C data remote -v`.
   - **There is one:** `git -C data push`. If the push is rejected because the remote is ahead, run `git -C data pull --rebase`, then push again. Stop and ask if the rebase has conflicts.
   - **There is none:** offer to create a **private** repository with the GitHub CLI and wait for a yes:

     ```bash
     gh repo create <owner>/cert-prep-data --private --source data --push
     ```

     After it runs, check with `gh repo view <owner>/cert-prep-data --json visibility` that the visibility is `PRIVATE`. Never create the data repository as public: it holds the learner's history and personal copies of exam guides.
3. Report what was pushed (the number of commits) and the repository URL.

On another machine, the learner clones the kit, then clones the data repository into it: `git clone <data-repo-url> data`.

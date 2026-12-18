---
name: cert-review
description: Build a recap for the active certification from the learner's mistake log, quiz sessions and progress — recurring misconceptions, the state of the spaced-repetition queue, rules of thumb, targeted drills and a readiness verdict against the cert plan's criteria. Use at the end of a domain, before a mock, or before booking the exam.
argument-hint: "[cert-id] [domain | all]"
---

# Review and readiness

**Paths.** `progress.md`, `mistakes.md`, `results.jsonl`, `cheatsheet.md` and `sessions/` are the cert's state files in `data/<id>/`. `cert.md`, `blueprint.md`, `plan.md`, `resources.md` and `labs/` are its definitions in `certs/<id>/`. The profile is `data/profile.md`. See `CLAUDE.md`.

Follow the "Before every session" steps in `CLAUDE.md`. Then read:
- the cert's whole `mistakes.md` and `progress.md`;
- the readiness criteria in `plan.md`;
- the session logs from the last 14 days.

Unless the argument is `all`, limit the review to the requested domain.

## 1. Queue health

Report the spaced-repetition queue in one short table:
- how many entries are in each box (1, 2, 3, 4, done);
- how many are overdue (next review before today);
- how many are due in the next 7 days.

If 10 or more are overdue, recommend clearing them with `/cert-quiz due` before any new material.

## 2. Find the patterns

Group the open entries (not `done`) by **misconception** first, then by AP tag and by objective. Different questions often share one wrong belief, and that belief is what to fix.

Classify each group:

| Class | Meaning |
|---|---|
| **Stubborn** | Back in box 1 two or more times ("Seen again" has 2+ dates) |
| **Recurring** | Three or more entries share the misconception or AP tag |
| **Improving** | In box 3 or higher, with the last two reviews correct |
| **Concept gap** | Mistakes on one objective with no AP tag. This usually means missing knowledge, not a judgment slip |

## 3. Write the recap

Write it in the profile language and keep it to one or two screens:

1. **Stubborn and recurring misconceptions (top 3).** For each:
   - the wrong belief, quoted from the log;
   - why it feels right;
   - the correct mental model;
   - a mini-example;
   - the rule of thumb.
2. **Concept gaps:** the objectives to re-study, each with the `/cert-study <id>` command and the lab section to redo.
3. **Five drill questions** aimed at the stubborn and recurring groups, asked one at a time.
   - Use the breakdown from `.claude/skills/cert-quiz/references/mistake-breakdown.md` on every miss.
   - Update the boxes the same way `due` mode does, and append each answer to `results.jsonl` with `"mode":"review"`.
4. **Personal decision cheat sheet:** a table of "if the scenario says X, prefer Y over Z", built from this learner's own mistakes rather than generic advice.
   - Save it to `cheatsheet.md` in `data/<id>/`.
   - Merge new rows into the existing file rather than overwriting it.

## 4. Readiness verdict (for `all`, or when asked)

Check each readiness criterion in the cert's `plan.md` against the evidence in `progress.md`, `mistakes.md` and the mock table.

Report:
- one line per criterion: met / not met, with the evidence;
- a verdict: **Ready to book**, **Almost** (list the remaining gaps and an estimate in days), or **Not yet**.

Write the verdict and today's date into the "Readiness verdict" section of `progress.md`.

When the verdict is **Ready to book**, remind the learner to re-check the official guide version and the eligibility rules before booking. After they pass, update the roadmap in `data/profile.md` and offer `/cert-setup` for the next cert.

Never delete entries in `mistakes.md`. The history stays useful for related certs.

## Finally

Commit the state changes in `data/`, as described under "After every session" in `CLAUDE.md`.

---
name: cert-review
description: Build a recap for the active certification from the learner's mistake log, quiz sessions and progress — recurring error patterns, rules of thumb, targeted drills and a readiness verdict against the cert plan's criteria. Use at the end of a domain, before a mock, or before booking the exam.
argument-hint: "[cert-id] [domain | all]"
---

# Review and readiness

Follow the "Before every session" steps in `CLAUDE.md`. Read the cert's whole `mistakes.md`, `progress.md`, the readiness criteria in `plan.md`, and the session logs from the last 14 days.

## 1. Find the patterns

Group the mistakes by AP tag and by objective, limited to the requested domain unless the argument is `all`. For each group, count the occurrences and the "Seen again" dates.

Classify each group:

| Class | Meaning |
|---|---|
| **Recurring** | 3 or more occurrences, or seen again in the last 7 days |
| **Fading** | Last seen 7 or more days ago, and correct since |
| **Concept gap** | Mistakes on one objective with no AP tag. This usually means missing knowledge, not a judgment slip |

## 2. Write the recap

Write it in the profile language and keep it to one screen:

1. **Top 3 recurring patterns.** For each: one sentence on what keeps going wrong, the rule of thumb that fixes it, and a mini-example.
2. **Concept gaps:** the objectives to re-study, each with the matching `/cert-study <id>` command.
3. **Five drill questions** on the recurring patterns. Ask them one at a time, as in `cert-quiz` practice mode, and log the results the same way.
4. **Decision cheat sheet:** a short table of "if the scenario says X, prefer Y over Z", built from this learner's mistakes rather than generic advice.

## 3. Readiness verdict (for `all`, or when asked)

Check each readiness criterion in the cert's `plan.md` against the evidence in `progress.md`, `mistakes.md` and the mock table.

Report:
- one line per criterion: met / not met, with the evidence;
- a verdict: **Ready to book**, **Almost** (list the remaining gaps and an estimate in days), or **Not yet**.

Write the verdict and today's date into the "Readiness verdict" section of `progress.md`.

When the verdict is **Ready to book**, remind the learner to re-check the official guide version and the eligibility rules before booking. After they pass, update the roadmap in `profile.md` and offer `/cert-setup` for the next cert.

## 4. Mark what's resolved

For patterns now classified **Fading** that have stayed correct in 3 or more later questions, add `resolved YYYY-MM-DD` to the entry's "Seen again" line. Don't delete entries. The history stays useful for related certs.

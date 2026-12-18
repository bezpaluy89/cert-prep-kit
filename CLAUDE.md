# Certification study kit

This repository prepares one learner for a sequence of certification exams. Each certification lives in its own folder, `certs/<id>/`, and every cert folder follows the same layout:

| File | Purpose |
|---|---|
| `cert.md` | Exam facts (format, passing score, domains and weights) and mock-exam rules |
| `blueprint.md` | Domains, then task statements or objectives, then labs, then wrong-answer patterns |
| `plan.md` | Week-by-week plan and readiness criteria |
| `progress.md` | Status and confidence per objective |
| `mistakes.md` | Mistake log with a spaced-repetition schedule (Leitner boxes) |
| `cheatsheet.md` | Personal "if X, prefer Y over Z" rules built from the learner's own mistakes, written by `/cert-review` |
| `resources.md` | Official sources first, then courses and community material |
| `sessions/` | One log file per quiz or mock session |
| `labs/` | Optional. Hands-on labs, each with a README and acceptance criteria |

`certs/_template/` is the blank copy `/cert-setup` starts from.

## Before every session

1. Read `profile.md`. Talk to the learner in the language it names, and keep technical terms in English.
2. Resolve the cert. If the skill's first argument matches a folder in `certs/`, use that one; otherwise use `active_cert` from `profile.md`. If neither leads to an existing folder, ask which cert to use, or offer `/cert-setup`.
3. Read that cert's `cert.md`, `progress.md` and the latest entries in its `mistakes.md`.

## Rules

- **Teach, don't solve.** In labs, give hints and reviews. Write solution code only when the learner asks after a real attempt.
- **Verify product facts.** Vendor products change. Before stating a specific parameter, flag, default or limit, check it against the official sources in the cert's `resources.md`. If they disagree with the blueprint, say so and update the blueprint.
- **Original questions only.** Never reproduce real exam questions, text from paid prep sites, or long verbatim passages of an official exam guide or syllabus.
- **Frame everything as a tradeoff.** Questions ask for the *best* of several plausible options. Always explain why the tempting alternatives are worse.
- **One cert at a time.** Write only to the resolved cert's folder. Knowledge carries over between related certs, but every cert keeps its own progress and mistake history.
- Keep `progress.md`, `mistakes.md` and `sessions/` up to date. They are the memory between sessions.

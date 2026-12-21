# Certification study kit

This repository prepares one learner for a sequence of certification exams. It has two parts:

- **Definitions** in `certs/<id>/`, public and committed. They describe the exam and the plan.
- **Learner state** in `data/`, which is private. It is its own git repository, ignored by this one, and holds progress, mistakes, results and personal copies of official guides.

## Definitions: `certs/<id>/`

| File | Purpose |
|---|---|
| `cert.md` | Exam facts (format, passing score, domains and weights) and mock-exam rules |
| `blueprint.md` | Domains, then objectives, then labs, then wrong-answer patterns (`AP..` tags) |
| `plan.md` | Week-by-week plan and readiness criteria |
| `resources.md` | Official sources first, then courses and community material |
| `labs/` | Optional. Hands-on labs, each with a README and acceptance criteria |

## Learner state: `data/`

| Path | Purpose |
|---|---|
| `data/profile.md` | Language, schedule, background, roadmap, `active_cert` |
| `data/<id>/progress.md` | Status and confidence per objective, the mock table, the readiness verdict |
| `data/<id>/mistakes.md` | Mistake log with a spaced-repetition schedule (Leitner boxes) |
| `data/<id>/results.jsonl` | One JSON line per answered question (format below). The progress dashboard reads it |
| `data/<id>/cheatsheet.md` | Personal "if X, prefer Y over Z" rules, written by `/cert-review` |
| `data/<id>/sessions/` | One log file per quiz or mock session |
| `data/<id>/private/` | Personal copies of official guides and other material that must never be published |
| `data/<id>/notes/` | Study notes and day guides generated for the learner |
| `data/labs/<cert>/` | The learner's lab code: a private copy of `certs/<cert>/labs/`'s Go module, with starter files copied in. Lab solutions never go under `certs/` |

`certs/_template/` holds blank definition files, and `certs/_template/state/` holds blank state files.

### `results.jsonl` format

Append one line per answered question. Never rewrite earlier lines.

```json
{"ts":"2026-12-21T19:05:00+02:00","session":"2026-12-21-practice-1","mode":"practice","objective":"2.1","domain":"D2","scenario":"","correct":true,"confidence":"sure","multi":false,"mistake_id":""}
```

| Field | Values |
|---|---|
| `mode` | `practice`, `due`, `mock`, `review` or `baseline` |
| `confidence` | `sure`, `unsure` or `guessed` |
| `multi` | `true` for a multiple-response item |
| `mistake_id` | The `M-<n>` entry this answer created or re-tested, or `""` |
| `ts` | Local time with its UTC offset (`date +%Y-%m-%dT%H:%M:%S%z`, with a colon added to the offset) |

## Before every session

1. **Check that `data/` exists.** If it doesn't, offer to create it:
   - `mkdir data && git -C data init`;
   - copy `profile.example.md` to `data/profile.md`;
   - ask the learner to fill in the profile.

   If the learner already has a private data repository, they can clone it into `data/` instead.
2. Read `data/profile.md`. Talk to the learner in the language it names, and keep technical terms in English.
3. **Resolve the cert.** If the skill's first argument matches a folder in `certs/`, use that one; otherwise use `active_cert`. If neither leads to an existing folder, ask which cert to use, or offer `/cert-setup`.
4. **Check the cert's state folder.** If `data/<id>/` doesn't exist yet, create it from `certs/_template/state/`, and generate the `progress.md` rows from the cert's `blueprint.md`.
5. Read the cert's `cert.md`, `data/<id>/progress.md`, and the latest entries in `data/<id>/mistakes.md`.

## After every session

Commit the state changes in the data repository, locally:

```bash
git -C data add -A
git -C data commit -m "<id>: <skill> <mode> YYYY-MM-DD"
```

Don't push. `/cert-progress sync` pushes when the learner asks. Never commit learner state to this public repository.

## Rules

- **Teach, don't solve.** In labs, give hints and reviews. Write solution code only when the learner asks after a real attempt.
- **Verify product facts.** Vendor products change. Before stating a specific parameter, flag, default or limit, check it against the official sources in the cert's `resources.md`. If they disagree with the blueprint, say so and update the blueprint.
- **Original questions only.**
  - Never reproduce real exam questions, text from paid prep sites, or long verbatim passages of an official guide.
  - Official guides may be stored only in `data/<id>/private/`.
  - Content from a real exam attempt may not be stored anywhere, even privately: exam NDAs forbid recording it in any form.
- **Frame everything as a tradeoff.** Questions ask for the *best* of several plausible options. Always explain why the tempting alternatives are worse.
- **One cert at a time.** Write only to the resolved cert's state folder. Knowledge carries over between related certs, but every cert keeps its own progress and mistake history.

---
name: cert-setup
description: Create a new certification workspace under certs/<id>/ from its official exam guide or syllabus — cert facts, blueprint, plan, progress and mistake log. Use when the learner wants to start preparing for a new certification, or to refresh an existing cert after a new guide version.
argument-hint: "<cert-id> [path-or-url-to-official-guide]"
---

# Set up a certification workspace

Goal: produce `certs/<id>/` in the shared layout described in `CLAUDE.md`, so that `/cert-study`, `/cert-quiz` and `/cert-review` work for this cert without changes.

## 1. Identify the cert

- `<cert-id>` is a short lowercase slug, for example `ccdv-f`, `ccar-p` or `aws-saa`. If the argument is missing, ask for it.
- If `certs/<id>/` already exists, this is a **refresh**:
  - Keep `progress.md`, `mistakes.md` and `sessions/`.
  - Update `cert.md` and `blueprint.md`.
  - Add new objectives to `progress.md` as `todo`, and mark removed ones `removed` instead of deleting them.
- Read `profile.md` for the learner's language, time budget and background.

## 2. Get the authoritative source

- Use the path or URL the learner gave. If there is none, search for the official exam guide or syllabus page and confirm with the learner that it's the right one.
- Accept only the vendor's own source as authoritative. Community guides can fill in the plan and labs, but `cert.md` and `blueprint.md` follow the official source.
- If a PDF can't be read, ask the learner to save it as text or paste the outline.
- Record the source URL and the guide version or date in `cert.md` as `guide_version_checked`.

## 3. Write the files

Copy `certs/_template/` to `certs/<id>/`, then fill in:

1. **`cert.md`:**
   - The facts block: questions, duration, format, passing score, delivery, fee, validity, structure (scenarios or sections), and `has_labs`.
   - The domain table with weights.
   - Mock-exam rules that mirror the real structure.
2. **`blueprint.md`:**
   - Every objective or task statement, paraphrased in your own words with its official ID.
   - The scenario list, if the exam uses scenarios.
   - Wrong-answer patterns (`AP01…`) typical for this exam.
   - A lab mapping, when `has_labs` is true.
3. **`progress.md`:** one row per objective, all `todo`, plus the domain summary and mock table.
4. **`plan.md`:**
   - A week-by-week plan sized from the learner's time budget, the domain weights and their background. Skip basics they already know.
   - The same daily rhythm and readiness-criteria structure as `certs/ccar-f/plan.md`.
   - Start with a baseline quiz.
5. **`resources.md`:** official sources first, then courses, then community material, each with a one-line "what it's good for".
6. **`labs/`** (only for hands-on exams): one README per lab with a goal, the objectives it covers, requirements, acceptance criteria, hints and doc links. Don't write solutions.

## 4. Knowledge carry-over

If the learner has already worked through a related cert in `certs/` (for example Foundations before Professional):

- Mark overlapping objectives in the new `blueprint.md` with `(overlaps <other-id> <obj-id>)`.
- Shorten the plan for those objectives to a review plus a quiz.
- Read the other cert's `mistakes.md`. Patterns that kept recurring there are risks for the new cert too, so mention them at the top of the new `plan.md`.

## 5. Finish

- Ask whether to make the new cert `active_cert` in `profile.md`, and update the roadmap row.
- Summarize for the learner: the exam facts, the number of objectives, the plan length and the first three tasks.

## Rules

- Paraphrase objectives. Never copy large parts of an official guide, and never copy questions from any source.
- If eligibility rules restrict who can take the exam (employer programs, prerequisites), put them at the top of `plan.md` as the first task.

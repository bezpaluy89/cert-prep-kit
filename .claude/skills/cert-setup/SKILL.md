---
name: cert-setup
description: Create a new certification workspace from its official exam guide or syllabus — definitions under certs/<id>/ (cert facts, blueprint, plan, resources, labs) and the learner's private state under data/<id>/ (progress, mistake log, results). Use when the learner wants to start preparing for a new certification, or to refresh an existing cert after a new guide version.
argument-hint: "<cert-id> [path-or-url-to-official-guide]"
---

# Set up a certification workspace

Goal: produce the cert's definitions in `certs/<id>/` and its state in `data/<id>/`, in the layout described in `CLAUDE.md`. Then `/cert-study`, `/cert-quiz`, `/cert-review` and `/cert-progress` work for it without changes.

## 1. Identify the cert

- `<cert-id>` is a short lowercase slug, for example `ccdv-f`, `ccar-p` or `aws-saa`. If the argument is missing, ask for it.
- Read `data/profile.md` for the learner's language, time budget and background. If `data/` doesn't exist, follow step 1 of "Before every session" in `CLAUDE.md` first.
- If `certs/<id>/` already exists, this is a **refresh**:
  - Update `cert.md` and `blueprint.md`.
  - Never touch the history in `data/<id>/`. In `progress.md`, add new objectives as `todo` and mark removed ones `removed` instead of deleting them.

## 2. Get the authoritative source

- Use the path or URL the learner gave. If there is none, search for the official exam guide or syllabus and confirm with the learner that it's the right one and the current version. Exams get revised, so check the effective date.
- Only the vendor's own document is authoritative. Community guides can inform the plan and labs, but `cert.md` and `blueprint.md` follow the official source.
- Save a personal copy to `data/<id>/private/`, never under `certs/`.
- If a PDF can't be read directly, extract its text with a tool available locally, or ask the learner to paste the outline.
- Record the source URL and the guide version and effective date in `cert.md` (`official_guide`, `guide_version_checked`).

## 3. Write the definitions (`certs/<id>/`, public)

Copy `certs/_template/*.md` to `certs/<id>/` (not `state/`), then fill in:

1. **`cert.md`:**
   - The facts block: items, scored vs unscored, duration, item format (single or multiple response, scenarios or artifacts), passing score, delivery, fee, validity, prerequisites, and `has_labs`.
   - The domain table with weights.
   - Mock-exam rules that mirror the real structure and item style, including whether unanswered items are allowed.
2. **`blueprint.md`:**
   - Every objective, paraphrased in your own words, with stable IDs. Use the official IDs where they exist, or `domain.skill` in guide order.
   - Scenarios, if the exam has a bank.
   - Wrong-answer patterns. Reuse existing `AP` tags from other certs for the same pattern, so mistakes carry over, and add new numbers for new ones.
   - The lab mapping.
3. **`plan.md`:**
   - A week-by-week plan sized from the time budget, the weights and the background.
   - The daily rhythm (due reviews first), Saturday reviews, and mocks in the last two weeks.
   - Readiness criteria, as in the existing certs' plans.
   - Start with the eligibility check and a baseline quiz.
4. **`resources.md`:** official sources first, then courses, then community material, each with what it's good for.
5. **`labs/`** (only for hands-on exams):
   - Reuse labs from related certs by linking to them, with a short add-on for what's different.
   - Write new lab READMEs only for what's new: goal, objectives, tasks, acceptance criteria, hints, doc links.
   - Never write solutions.

## 4. Create the state (`data/<id>/`, private)

- Copy `certs/_template/state/` to `data/<id>/`.
- Generate one `progress.md` row per objective (all `todo`), the domain summary with weights, and empty mock and readiness sections.
- Create an empty `results.jsonl` and `private/`.

## 5. Carry knowledge over

If related certs exist in `certs/` and `data/`:

- Mark overlapping objectives in **both** blueprints: `(overlaps <other-id> <obj-ids>)`.
- In the plan of whichever cert comes later in the roadmap, shorten the overlapping objectives to a review plus a quiz.
- Read the other cert's `mistakes.md`. Misconceptions that kept recurring there are risks for the new cert, so list them at the top of the new `plan.md`.

## 6. Finish

- Ask whether to make the new cert `active_cert` in `data/profile.md`, and update the roadmap.
- Commit the definitions to this repository, and the state to `data/` (see `CLAUDE.md`).
- Summarize for the learner: the exam facts, the number of objectives, the overlaps found, the plan length and the first three tasks.

## Rules

- Paraphrase objectives. Never copy large parts of an official guide into `certs/`, and never copy questions from any source.
- If registration is restricted (employer programs, prerequisites), make the check the first task in `plan.md`.

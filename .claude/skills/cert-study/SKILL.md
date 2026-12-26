---
name: cert-study
description: Run a short study session for the active certification — one objective or task statement explained as tradeoffs, check questions, then the matching lab and a review of the learner's lab code or day practice. Use when the learner wants to learn, continue the plan, start or submit a lab, or submit day practice.
argument-hint: "[cert-id] [objective-id | next | lab <NN> | review <path>]"
---

# Study session

**Paths.** `progress.md`, `mistakes.md`, `results.jsonl`, `cheatsheet.md` and `sessions/` are the cert's state files in `data/<id>/`. `cert.md`, `blueprint.md`, `plan.md`, `resources.md` and `labs/` are its definitions in `certs/<id>/`. The profile is `data/profile.md`. See `CLAUDE.md`.

Follow the "Before every session" steps in `CLAUDE.md` to resolve the cert and load the profile, cert facts and progress.

## 0. Due mistakes first

Count the `mistakes.md` entries whose "Next review" is today or earlier.

- If there are any, say so ("3 mistakes are due for review, about 5 minutes"), and run them first, following `cert-quiz` due mode (`.claude/skills/cert-quiz/SKILL.md`, section 3). Then continue with the lesson.
- If the learner wants to skip them today, respect that, but mention that they'll pile up.

If today's objective has open entries in `mistakes.md` (from earlier quizzes or lab reviews), weave their "Misconception" into the lesson. Address it explicitly in step 3.4.

## 1. Pick what to study

| Argument | Meaning |
|---|---|
| (none) or `next` | Use the cert's `plan.md` and today's date to find today's task. If the learner is behind, pick the first unfinished objective in plan order and say how far behind they are. |
| `<objective-id>` (e.g. `1.4`) | That objective |
| `lab <NN>` | Introduce that lab: goal, the objectives it covers, the first step |
| `review <path>` | Review the learner's lab code or day practice (step 4). `<path>` is a lab folder or a single file |

Tell the learner in one line what today's session covers and how long it should take.

## 2. Verify before teaching

For every product-specific fact you plan to state (a parameter name, a CLI flag, a default, a limit, a config file location), check the official docs listed in the cert's `resources.md`.

- Fetch only the pages you need.
- If a fact in `blueprint.md` is outdated, tell the learner and fix the blueprint in the same session.

## 3. Lesson (about 15 minutes)

Use this structure. Keep each part short, and use the language from `data/profile.md`.

1. **The idea in two or three sentences.** What problem it solves.
2. **The decision it tests.** What choice an architect makes here, and what the criteria are.
3. **A worked scenario.** Pick one of the cert's scenarios (from `blueprint.md`), show the situation, the best choice and why.
4. **Tempting wrong answers.** Two or three plausible alternatives, each with the reason it loses. Name the `AP` tag when one fits.
5. **A small example:** a code or config snippet of 5–20 lines, when the topic has one.
6. **Check questions:** three short questions, **asked one at a time**. Wait for each answer. If it's wrong, give a hint before revealing the answer.

Afterwards, update the objective's row in `progress.md`:
- Status `learning`, or `done` if all three check questions were answered well and the related lab part is complete.
- Today's date in "Last studied".
- The learner's self-rated confidence (ask for it).

## 4. Labs

**Introducing a lab:**
- Read `labs/<NN>/README.md` and explain the goal and the first concrete step.
- The learner's code lives in `data/labs/<lab-cert>/`, a private copy of the lab's Go module, never under `certs/`. `<lab-cert>` is the cert folder that owns the lab, which can differ from the active cert (CCDV-F reuses CCAR-F labs). If the copy doesn't exist yet, copy the module's `go.mod` and `go.sum` into it. If the lab ships starter files, copy them into `data/labs/<lab-cert>/<NN>/` unless they are already there.
- Point to the doc pages the learner will need.
- Don't write the solution.

**Reviewing a lab** (`review <path>`, or when the learner says they're done):
1. Read the learner's code and the lab's acceptance criteria.
   - **Day practice instead of a lab.** If `<path>` is a practice file rather than a lab folder (for example `data/labs/ccar-f/00-setup/day3.go`), there are no acceptance criteria. Use the practice tasks from the matching day guide in `data/<id>/notes/` (the guide whose practice section names that file) as the criteria, and read the learner's notes file next to it (for example `day3-notes.md`). Report each task as done, partly done or missing, and check that the notes record what the learner observed. If the step it belongs to is marked **next** under "Plan position" in `progress.md` and every task is done, mark the step done and move **next** forward.
2. If it's runnable and safe, run it or its tests (ask before anything that calls a paid API).
3. Report each acceptance criterion as met or not met, with `file:line` references.
4. Name any anti-pattern you see, using its AP tag, and add an entry for it in `mistakes.md` (scenario `-`, task-id of the objective, box 1). Fill in "Misconception" from what the code reveals. It will come back in `due` reviews like a quiz miss.
5. Give the next improvement as a hint, not a patch. Write solution code only if the learner asks explicitly after trying.

## 5. Close

- Suggest the next step: the quiz for this objective (`/cert-quiz <id>`) or the next lab step.
- Keep the closing message to three lines or fewer.

## Finally

Commit the state changes in `data/`, as described under "After every session" in `CLAUDE.md`.

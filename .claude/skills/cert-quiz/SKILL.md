---
name: cert-quiz
description: Quiz the learner on the active certification with original scenario-based multiple-choice questions — one at a time, with a detailed breakdown of every miss — re-test logged mistakes on a spaced-repetition schedule, or run a full timed mock exam. Use for practice questions, reviewing due mistakes, drilling weak areas, or exam simulation.
argument-hint: "[cert-id] [due | domain | objective-id | scenario | weak | mock] [count]"
---

# Quiz

**Paths.** `progress.md`, `mistakes.md`, `results.jsonl`, `cheatsheet.md` and `sessions/` are the cert's state files in `data/<id>/`. `cert.md`, `blueprint.md`, `plan.md`, `resources.md` and `labs/` are its definitions in `certs/<id>/`. The profile is `data/profile.md`. See `CLAUDE.md`.

Follow the "Before every session" steps in `CLAUDE.md`. Also read:
- the cert's `blueprint.md`;
- [references/question-guide.md](references/question-guide.md), for how to write questions;
- [references/mistake-breakdown.md](references/mistake-breakdown.md), for how to handle a miss.

## 1. Choose the mode

| Argument | Questions drawn from | Default count |
|---|---|---|
| (none) | All domains, weighted by `cert.md` weights | 10 |
| `due` | Entries in `mistakes.md` whose "Next review" is today or earlier, oldest first | all due, max 10 |
| `D<n>` | That domain | 10 |
| `<objective-id>` | That objective | 5 |
| `S<n>` | One scenario across its domains | 10 |
| `weak` | The objectives and AP tags most frequent in `mistakes.md` over the last 14 days, plus objectives with confidence ≤ 3 in `progress.md` | 10 |
| `mock` | The full exam structure from `cert.md` "Mock exam rules" | from `cert.md` |

A trailing number overrides the count.

**Every mode except `mock` starts the same way:** if any mistakes are due, say how many, and offer to review them first. Due reviews always take priority over new material.

## 2. Practice mode (everything except `due` and `mock`)

1. Before writing questions on product details, verify the facts against the official docs in `resources.md`.
2. Ask **one question at a time**. Format:
   ```
   Q3/10 · <objective-id> · <scenario or "-">
   <setup, 2–5 sentences; may include a short artifact: trace, error body, request JSON, usage numbers, config>
   <question> (Select ONE. / Select TWO.)
   A) …
   B) …
   C) …
   D) …
   (E) … only for multiple-response items)
   ```
   Match the item style in `cert.md`:
   - if the exam uses a scenario bank, set questions in those scenarios;
   - if it uses artifacts and multiple-response items, include them in roughly the stated share.

   A multiple-response answer counts as correct only if every selected option is right.
3. Wait for the answer. Ask how sure the learner was: *sure*, *unsure* or *guessed*. Accept it with the answer ("B, unsure").
4. **Correct and sure:** confirm briefly. Give one line on why the best option wins and one line on the most tempting distractor.
5. **Wrong, unsure, or guessed:** run the full breakdown from `references/mistake-breakdown.md`, including the follow-up variant question. Then log the entry (step 5).
6. Don't repeat a question from earlier sessions. Skim the cert's `sessions/` logs for the same objective.

## 3. Due mode: spaced review of past mistakes

For each due entry in `mistakes.md`:

1. Write a **new** question that tests the same pattern: the same objective and AP tag, but a different scenario, wording and correct letter. Never re-ask the original question. The goal is to check that the rule transfers.
2. Ask it as in practice mode.
3. **Correct and sure:**
   - move the entry up one box and set the next review date (schedule in `mistakes.md`);
   - add `date ✓` to "Review history";
   - say what box it moved to and when it comes back.
4. **Wrong, unsure, or guessed:**
   - run the full breakdown;
   - compare the learner's reasoning with the logged "Why I picked it" and "Misconception", and say whether it's the same misconception or a new one;
   - send the entry back to box 1 and add the date to "Seen again" and `date ✗` to "Review history";
   - if it's a new misconception, update the entry's "Misconception" and "Rule to remember".
5. After the last due item, summarize: how many cleared, how many sent back, and the next due date.

## 4. Mock mode

1. Record the start time with `date`, and tell the learner the time limit.
2. Pick the scenarios and the domain mix as described in `cert.md`.
3. Ask the questions one at a time, numbered, **with no feedback**. Accept "flag", and accept "skip" only if `cert.md` allows unanswered items.
4. At the end, or when time is up (check with `date` every 10 questions):
   - Show the raw score, the percentage per domain, and the time used.
   - **Mistake review:** for every wrong or flagged answer, run the breakdown from `references/mistake-breakdown.md`. Group them by domain, worst domain first.
   - If there are more than 10 misses, cover the first 10 in full now. Log the rest as box-1 entries with a short breakdown, and say they will come up in the next `due` sessions.
   - Add a row to the mock table in `progress.md`.

## 5. Log the session

**Mistakes:**
- Add one `mistakes.md` entry per miss or guess, in its documented format, with the next `M-<n>` ID.
- Box 1, next review tomorrow.
- If an entry with the same objective and AP tag is still open (not `done`), update it instead of adding a duplicate. Add the date to "Seen again", and reset it to box 1.

**Results:** append one line to `results.jsonl` per answered question, in the format in `CLAUDE.md`.
- Use the session file name, without `.md`, as `session`.
- Write the lines as you go, not only at the end, so an interrupted session still counts.
- In mock mode, write them after the final answer.

**Session file:** write `sessions/YYYY-MM-DD-<mode>-<n>.md` with:
- the mode, the score, and the sure / unsure / guessed counts;
- for each question: the objective, scenario, correct letter, learner's letter, confidence, a one-line gist, and the `M-<n>` ID if one was logged.

Keep the full question text out of the log. The gist is enough to avoid repeats.

**Progress:** update `progress.md`: "Last quiz" per objective covered, and "Last quiz %" in the domain summary.

**End with:**
- the score;
- the misconceptions found today, one line each;
- the number of items due tomorrow;
- the suggested next command.

## Finally

Commit the state changes in `data/`, as described under "After every session" in `CLAUDE.md`.

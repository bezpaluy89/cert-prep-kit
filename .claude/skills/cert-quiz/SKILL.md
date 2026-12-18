---
name: cert-quiz
description: Quiz the learner on the active certification with original scenario-based multiple-choice questions — one at a time, with an explanation of every wrong option — or run a full timed mock exam. Logs every miss to the cert's mistake log. Use for practice questions, drilling weak areas, or exam simulation.
argument-hint: "[cert-id] [domain | objective-id | scenario | weak | mock] [count]"
---

# Quiz

Follow the "Before every session" steps in `CLAUDE.md`. Also read the cert's `blueprint.md` and [references/question-guide.md](references/question-guide.md).

## 1. Choose the mode

| Argument | Questions drawn from | Default count |
|---|---|---|
| (none) | All domains, weighted by `cert.md` weights | 10 |
| `D<n>` | That domain | 10 |
| `<objective-id>` | That objective | 5 |
| `S<n>` | One scenario across its domains | 10 |
| `weak` | The objectives and AP tags most frequent in `mistakes.md` over the last 14 days, plus objectives with confidence ≤ 3 in `progress.md` | 10 |
| `mock` | The full exam structure from `cert.md` "Mock exam rules" | from `cert.md` |

A trailing number overrides the count.

## 2. Practice mode (everything except `mock`)

1. Before writing questions on product details, verify the facts against the official docs in `resources.md` (see `cert-study` step 2).
2. Ask **one question at a time**. Format:
   ```
   Q3/10 · <objective-id> · <scenario>
   <scenario setup, 2–5 sentences>
   <question>
   A) …
   B) …
   C) …
   D) …
   ```
3. Wait for the answer. Then:
   - Say whether it's correct.
   - Explain why the correct option is best.
   - Explain **why each other option is worse**, one line each, naming the AP tag where it applies.
   - Give one "rule to remember" sentence.
4. If the answer was wrong, or the learner says they guessed, add an entry to `mistakes.md` in its documented format. If the same pattern is already logged, add today's date to its "Seen again" line instead of duplicating it.
5. Don't repeat a question from earlier sessions. Skim the cert's `sessions/` logs for the same objective.

## 3. Mock mode

1. Record the start time with `date`, and tell the learner the time limit.
2. Pick the scenarios and the domain mix as described in `cert.md`.
3. Ask the questions one at a time, numbered, **with no feedback**. Accept "skip" and "flag".
4. At the end, or when time is up (check with `date` every 10 questions):
   - Show the raw score, the percentage per domain, and the time used.
   - Review every wrong answer and every flagged one, as in practice mode.
   - Log the misses to `mistakes.md`.
   - Add a row to the mock table in `progress.md`.

## 4. Save the session

Write `sessions/YYYY-MM-DD-<mode>-<n>.md` with:
- the mode and score;
- each question's objective, scenario, the correct letter, the learner's letter, and a one-line gist.

Keep the full question text out of the log. The gist is enough to avoid repeats.

Update `progress.md`: "Last quiz" per objective covered, and "Last quiz %" in the domain summary.

End with:
- the score;
- the two weakest objectives;
- the suggested next command (usually `/cert-study <id>` or `/cert-quiz weak`).

# CCAR-F mistake log

Every mistake becomes a review item that comes back on a schedule until it sticks.

- `/cert-quiz` adds an entry for every missed question and every correct answer that was only a guess.
- `/cert-study` adds lab review findings.
- `/cert-quiz due` re-tests the entries that are due.
- `/cert-review` looks for patterns across all entries.

## Review schedule (Leitner boxes)

| Box | Next review after | Meaning |
|---|---|---|
| 1 | 1 day | New, or missed again |
| 2 | 3 days | Correct once |
| 3 | 7 days | Correct twice in a row |
| 4 | 14 days | Correct three times in a row |
| done | — | Correct in box 4. Resolved, but the entry is kept |

A correct answer moves the entry up one box. A wrong answer sends it back to box 1, and adds the date to "Seen again".

## Entry format

```markdown
### M-<n> · YYYY-MM-DD · <task-id> · <AP tag or "concept"> · <scenario S1–S6 or "-">
- **Box:** 1 · **Next review:** YYYY-MM-DD
- **Question gist:** one line, in your own words
- **Picked / correct:** B / D
- **Why I picked it:** the reasoning that misled me
- **Misconception:** the wrong belief behind that reasoning, in one sentence
- **Deciding clue:** the detail in the scenario that should have pointed to the right answer
- **Rule to remember:** one sentence I can apply next time
- **Seen again:** (dates when the same pattern was missed again)
- **Review history:** (date ✓/✗ for every re-test)
```

Anti-pattern tags (AP01–AP14) are defined in `blueprint.md`.

## Entries

<!-- newest first; IDs never change -->

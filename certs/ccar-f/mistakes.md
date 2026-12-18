# CCAR-F mistake log

`/cert-quiz` adds an entry for every missed question and every correct answer that was only a guess. `/cert-study` adds lab review findings. `/cert-review` reads this file to target weak spots.

## Entry format

```markdown
### YYYY-MM-DD · <task-id> · <AP tag or "concept"> · <scenario S1–S6 or "-">
- **Question gist:** one line, in your own words
- **Picked / correct:** B / D
- **Why I picked it:** the reasoning that misled me
- **Rule to remember:** one sentence I can apply next time
- **Seen again:** (dates when the same pattern came back)
```

Anti-pattern tags (AP01–AP14) are defined in `blueprint.md`.

## Entries

<!-- newest first -->

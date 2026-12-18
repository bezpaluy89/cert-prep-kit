# Lab 06: Claude Code as a CI reviewer

**Covers:** 3.6 CI/CD · 4.6 multi-pass review · 1.6 decomposition
**Scenario:** S5, Claude Code in CI/CD

## Tasks

1. **Run headless.** Run Claude Code non-interactively (`claude -p`) on a diff, with JSON output. Parse the result with `jq`.
2. **Structured findings.** Make the output follow a schema: `findings[]`, each with `file`, `line`, `severity`, `category`, `message` and `suggestion`. Fail the job only on `severity == "high"`.
3. **GitHub Action.**
   - Add a workflow in a test repo that runs the review on every pull request.
   - It posts the findings as a PR comment.
   - Store the API key as a repository secret.
4. **Independent reviewer.** Generate a change in one session, then review it in a **separate** run with no access to the generator's reasoning. Compare with asking the generating session to review its own work (AP09).
5. **Multi-pass review.** For a PR touching 8 or more files, do:
   - pass 1: per file, local issues;
   - pass 2: one cross-file integration pass (interfaces, consistency, missed call sites).
   - Note what pass 2 found that pass 1 missed.
6. **CI context.** Add a CLAUDE.md section for CI: what to review, what to ignore (generated files), and the review criteria with examples of high vs low severity.

## Acceptance criteria

- [ ] The workflow runs on a PR and posts structured findings.
- [ ] The job's pass/fail depends on parsed severity, not on text matching.
- [ ] `NOTES.md` covers:
  - why an independent reviewer beats self-review;
  - when to use the Message Batches API for reviews (nightly bulk) vs synchronous calls (blocking PR checks, AP14).

## Hints

- Docs: https://code.claude.com/docs (headless mode / CLI reference, GitHub Actions).
- Explicit review criteria with examples cut false positives more than "be careful" instructions do (4.1).

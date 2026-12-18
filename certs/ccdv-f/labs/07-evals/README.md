# Lab 07: evals, judges and prompt revision

**Covers:** 4.1 evaluation design · 4.2 failure-mode diagnosis · 6.2 prompt revision · 5.2 release planning

Evaluate the lab 06 policy Q&A service, or the lab 02 support agent, the way you'd evaluate a production feature.

## Tasks

1. **Quality goal.** Write one measurable goal, for example "≥ 95% correct status, and 0 uncited claims, on the golden set".
2. **Golden set.**
   - Write 30–40 cases with expected outcomes, sliced by type: easy, ambiguous, unanswerable, conflicting, adversarial input.
   - Store them as JSONL in the lab folder.
3. **Eval runner.** A Go program runs every case and scores it with:
   - code checks wherever possible (status, citation validity, schema);
   - an LLM judge only for qualities code can't check (for example "is the answer faithful to the cited text").
4. **Calibrate the judge.**
   - Label 20 outputs yourself (pass or fail).
   - Run the judge on the same 20 and compute agreement.
   - Look at every disagreement, then revise the judge's rubric until agreement is acceptable. Write down your threshold.
   - An uncalibrated judge is not a metric (AP19).
5. **Per-slice reporting.** Report results per slice, not just overall (AP10).
6. **Failure diagnosis.** Take 5 failing cases. For each, classify the failure (hallucination, refusal, under-acting, context loss, format drift, inconsistency). Decide whether it comes from your integration code or from the model output, and name the fix for the cause (AP20).
7. **Prompt revision.**
   - Fix the prompt-caused failures with targeted revisions: clearer instructions, system vs user placement, a few examples, output constraints, input sanitization.
   - Re-run the full set, so that a fix doesn't break other cases.
   - Keep the eval as a regression test.
8. **Release planning (5.2).** Run the same eval on two model tiers, or two effort levels. In `NOTES.md`, say which you'd ship, at what cost per 1,000 questions, and how you'd use this eval when a new model version comes out.

## Acceptance criteria

- [ ] `go run ./07-evals` prints per-slice results, judge agreement, and cost.
- [ ] Judge agreement with your labels is measured and written down.
- [ ] At least 3 failures were fixed by prompt revision, with no regressions on the rest of the set.

## Hints

- Docs: https://platform.claude.com/docs (define success criteria, develop tests, prompt engineering).
- Keep judge prompts specific: one criterion per call, a pass/fail answer, and a short reason.

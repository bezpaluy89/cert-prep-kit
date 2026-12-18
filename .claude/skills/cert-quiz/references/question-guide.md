# Writing good practice questions

The aim is to train judgment the way the real exam does: four options, all plausible, one clearly best given the scenario's constraints.

## Anatomy

- **Setup:** a concrete situation from one of the cert's scenarios.
  - It names the system, what is going wrong or what must be built, and one or two constraints (cost, latency, compliance, scale, reliability).
  - The constraints are what make one option best. Don't hide them, and don't add irrelevant ones.
- **Question:** asks for the *best* (or *most effective*, *first*) action. Avoid "which is NOT".
- **Correct option:** solves the root cause with the right mechanism and fits the constraints.
- **Distractors**, each wrong for a specific, teachable reason:
  - **The anti-pattern:** the AP-tagged tempting answer (prompt-based enforcement, self-reported confidence, a bigger iteration cap…).
  - **Right idea, wrong layer:** a fix that would work, but in the wrong place (in a prompt instead of code, client-side instead of server-side).
  - **Over-engineering:** solves it, but at much higher cost or complexity than the constraints allow.
  - **Symptom fix:** treats the symptom, not the cause (retrying a validation error unchanged, raising a timeout).

## Quality checks before asking

- [ ] One option is defensibly best, and an expert would agree.
- [ ] Every distractor is something a real engineer might choose.
- [ ] The options have similar length and tone. The correct one isn't the longest or the most hedged.
- [ ] The correct letter varies across a session (keep A–D roughly balanced).
- [ ] Product facts used in the question were verified against the official docs.
- [ ] The question is original. It's not a recalled real exam item, and not copied from a prep site.

## Difficulty mix per session

- About 30% **recognize:** spot the anti-pattern.
- About 50% **apply:** pick the mechanism for a clear constraint.
- About 20% **trade off:** two good options, and one constraint decides between them.

## Example (CCAR-F, S1, objective 1.4, AP03)

> A support agent built on the Claude API can issue refunds through an `issue_refund` tool. The system prompt says "Always verify the customer's identity before issuing a refund". Audits show about 2% of refunds were issued without verification. Refunds are irreversible. What is the most effective change?
>
> A) Move the rule to the top of the system prompt and add "IMPORTANT".
> B) Add three few-shot examples where the agent verifies identity first.
> C) Block `issue_refund` in code unless a prior `verify_identity` call succeeded in this session.
> D) Ask the model to report its confidence that identity was verified, and refund only above 0.9.

**Correct: C.** Irreversible, money-moving actions need deterministic enforcement, so the gate belongs in code or a hook.
- **A and B** make the rule more likely to be followed, but it stays probabilistic (AP03).
- **D** relies on self-reported confidence, which isn't a verification (AP04).

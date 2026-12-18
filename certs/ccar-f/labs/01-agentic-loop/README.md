# Lab 01: a support agent with a hand-written agentic loop

**Covers:** 1.1 the agentic loop · 1.4 enforcement and handoff · 2.1 tool descriptions · 5.2 escalation
**Scenario:** S1, a customer support resolution agent

You'll write the loop yourself, without the SDK's tool runner. The exam expects you to know exactly what happens on each turn.

## Starting point

`agent.py` has the fake data, three tool schemas and a working `execute_tool()`. The loop in `run_agent()` is yours to write. Look for the `TODO` markers.

```bash
source ../../../../.venv/bin/activate   # the venv from lab 00
python agent.py "Hi, I'm alice@example.com, phone +380501112233. Order A-1001 arrived broken, I want my money back."
```

## Part A: the loop (1.1)

- [ ] Loop on `stop_reason`:
  - `tool_use`: run the tools and continue.
  - `end_turn`: print the answer and stop.
  - `max_tokens`: report a truncated answer.
  - `refusal`: stop and tell the user.
  - Handle `pause_turn` too, if it shows up.
- [ ] Append the **whole** `response.content` as the assistant turn, not just its text.
- [ ] Return **all** `tool_result` blocks from one response in **one** user message, each with its matching `tool_use_id`.
- [ ] A failing tool returns `is_error: true` with a useful message. It must not crash the loop.
- [ ] An iteration cap exists, but only as a safety net (AP02), and hitting it is logged as an anomaly.

## Part B: enforcement and handoff (1.4, 5.2)

- [ ] `issue_refund` is **blocked in code** unless `verify_customer` succeeded earlier in this run for the same customer. Return a clear `is_error` result explaining why.
- [ ] Add an `escalate_to_human` tool. It takes a **structured summary**: customer, issue, actions already taken, recommendation.
- [ ] Write explicit escalation criteria in the system prompt:
  - the customer asks for a human;
  - the request is outside the refund policy;
  - the same tool failed twice.
  - Not "the customer sounds angry" (AP05), and not "you're unsure" (AP04).

## Part C: tool descriptions (2.1)

- [ ] Rewrite the three tool descriptions. Each should cover purpose, inputs, outputs, edge cases, and when **not** to use it.
- [ ] Try a vague description such as `"get order"` and a precise one, and note any difference in tool choice. Write one paragraph in `NOTES.md`.

## Acceptance criteria

All checkboxes above are met, plus:

- [ ] These test prompts behave correctly:
  1. A refund with a verified customer.
  2. A refund attempt with no identity given.
  3. An unknown order ID.
  4. "I want to talk to a person."
- [ ] `/cert-study review labs/01-agentic-loop` finds no AP01–AP05 issues.

## Hints

- The current default model rejects forced `tool_choice` (`any` or `tool`). Use `auto` and steer the model in the prompt. `strict: true` on a tool keeps its arguments schema-valid.
- The starter enables server-side refusal fallbacks (`fallbacks="default"`). Keep it, and still handle `stop_reason == "refusal"`.
- Docs: Tool use overview, and "How to implement tool use", at https://platform.claude.com/docs

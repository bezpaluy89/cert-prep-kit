# Lab 08: context management and reliability

**Covers:** 5.1 long context · 5.2 escalation · 5.3 error propagation · 5.5 review · 5.6 provenance, plus prompt caching
**Scenarios:** S1 customer support, S3 research

Extend lab 01's support agent for long, messy conversations.

## Tasks

1. **Case facts block.**
   - Keep the verified customer, order IDs, amounts, promises made and open issues in a structured "case facts" block.
   - Update it after every tool call, and put it in a stable place in the context.
   - Run a 30-turn simulated conversation and check the agent still has the exact amounts at turn 30.
2. **Trim tool output.** Make `lookup_order` return a huge payload, then trim it to the fields the agent needs before it enters the context. Compare token usage.
3. **Escalation matrix.**
   - Write explicit criteria: an explicit request for a human, a policy exception, a third failed attempt, legal or safety keywords.
   - Test 8 conversations, including an angry customer with a simple issue. That one should **not** escalate (AP05).
4. **Ambiguity.** When a search returns two matching customers, the agent asks for an identifier instead of guessing.
5. **Error propagation.** When a tool fails, the agent tells the customer what it could and couldn't do. A failure is never presented as "no orders found" (AP07).
6. **Provenance.** Each policy answer quotes the policy section it relies on. Try the Citations feature with the policy as a `document` block.
7. **Prompt caching.**
   - Put the long policy document and tool definitions in a cached prefix.
   - Confirm `usage.cache_read_input_tokens > 0` on the second request.
   - Then break the cache on purpose with a timestamp in the system prompt, and see the hit rate drop.

## Acceptance criteria

- [ ] At turn 30 the agent states the exact amounts and promises from turn 3.
- [ ] The escalation tests: 8 of 8 decisions are correct, and each escalation includes a structured summary.
- [ ] Caching is proven with numbers from `usage`.
- [ ] `NOTES.md` covers:
  - where in the context the facts block goes, and why;
  - what silently invalidates the cache;
  - how you'd sample conversations for human QA.

## Hints

- Docs: https://platform.claude.com/docs (prompt caching, citations, context windows, compaction).
- The cache key is the exact prefix, in the order tools, then system, then messages. Anything that changes per request belongs after the last breakpoint.

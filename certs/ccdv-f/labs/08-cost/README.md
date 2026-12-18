# Lab 08: cost diagnosis, caching and model options

**Covers:** 5.1 generation mechanics · 5.2 tier selection · 5.3 cost optimization · 2.1 batch · 6.1 long-session context

## Tasks

1. **Baseline usage.**
   - Run lab 06's service (or lab 02's agent) on 50 questions.
   - Log every response's `usage`: input, output, cache creation and cache read tokens.
   - Compute the cost per question from current pricing, and find the **dominant cost driver** (AP18).
2. **Layered cache breakpoints.** The prefix has three layers:
   - the static system prompt and tools;
   - a per-customer document that changes a few times a day;
   - the user question.

   Place one breakpoint after the static part and one after the per-customer document. Then:
   - prove the cache hits with `cache_read_input_tokens`;
   - compute the saving;
   - show what happens with a single breakpoint after the question (AP17).
3. **Silent invalidators.** Add a timestamp to the system prompt, then randomize the tool order. Watch the cache hit rate drop each time, and fix both.
4. **Rolling breakpoint for chat.** In a 20-turn conversation, move the breakpoint forward each turn. Show the cache reads growing across turns.
5. **Batch.** Run the 50 questions through the Message Batches API. Compare cost and turnaround time, and say which paths in a real product could use batch (AP14).
6. **Effort and tiers.** Re-run a 10-question slice at different effort levels and on two tiers. Record quality (from lab 07's eval), latency and cost, then pick a configuration and justify it.
7. **Token budget.** For an agent loop, compare a hard `max_tokens` cut-off with a task budget, where the model knows its budget. Note the difference in how the run ends.

## Acceptance criteria

- [ ] A cost table: baseline, then after caching, after batch, and after the chosen tier and effort, each with $/question and % saved.
- [ ] Cache hits are proven with usage numbers. Both invalidators were found and fixed.
- [ ] `NOTES.md` explains the dominant cost driver, and why the chosen fix targets it.

## Hints

- Docs: https://platform.claude.com/docs (prompt caching, batch processing, pricing, effort, adaptive thinking, token counting).
- The cache key is the exact prefix, in the order tools, then system, then messages.

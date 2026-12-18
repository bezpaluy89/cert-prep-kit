# Lab 07: structured data extraction at scale

**Covers:**
- 4.1 explicit criteria
- 4.2 few-shot examples
- 4.3 schemas
- 4.4 validation-retry
- 4.5 batches
- 5.5 human review

**Scenario:** S6, structured data extraction

Extract invoice data from 20 short text invoices. Write them yourself, and make them messy: missing fields, two currencies, a total that doesn't add up, a credit note, and one document that isn't an invoice at all.

## Tasks

1. **Schema.** Define the invoice schema (a Go struct plus the matching JSON Schema). Include:
   - nullable fields for data that may be missing;
   - `document_type` with `"invoice" | "credit_note" | "other"`;
   - `currency` with an `"unclear"` option;
   - both `stated_total` and `line_items[]`.
2. **Structured output.** Get schema-valid JSON with structured outputs (`OutputConfig.Format` with a JSON schema), then unmarshal it into your struct. Try `Strict: anthropic.Bool(true)` on a tool as the alternative, and note the difference.
3. **Explicit criteria and few-shot.**
   - Write explicit rules for the ambiguous cases (what counts as a credit note, how to treat tax).
   - Add 2–3 varied examples covering edge cases, each with a short reason.
   - Measure accuracy before and after.
4. **Semantic validation.**
   - In code, check that `sum(line_items) == stated_total` within rounding, that dates are valid, and that the currency is consistent.
   - Schema-valid isn't the same as correct (AP13).
5. **Validation-retry.**
   - On a failed check, re-ask with the **specific** error ("line items sum to 118.00, but stated_total is 128.00").
   - Retry at most twice.
   - If the source simply doesn't contain the value, accept `null` instead of retrying.
6. **Batch.** Run all 20 through the Message Batches API.
   - Match results by `custom_id`, because the order isn't guaranteed.
   - Resubmit only the failed items.
   - Compare the cost with synchronous calls.
7. **Human review design.**
   - Report accuracy **per `document_type`**, not only overall (AP10).
   - Propose a review-sampling plan: which documents a human must check, and how you'd calibrate confidence on a labeled set.

## Acceptance criteria

- [ ] A script prints per-type accuracy and the retry statistics.
- [ ] No fabricated values. Missing data comes out as `null` or `"unclear"`.
- [ ] The batch run is matched by `custom_id`, with failures resubmitted.
- [ ] `NOTES.md` covers when to use batch vs sync, and why "retry until valid" can't fix missing source data.

## Hints

- Docs: https://platform.claude.com/docs (structured outputs, Message Batches, prompt engineering).
- Use `client.messages.count_tokens` to estimate cost before the batch.

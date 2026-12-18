# Lab 06: grounding, citations and structured output

**Covers:** 6.3 structured output and defensive parsing · 6.4 grounding and citation · 2.2 application boundaries

Build a Go "policy Q&A" service. It answers questions only from supplied policy documents, cites them, and returns a typed JSON response.

## Tasks

1. **Corpus.** Write 6–10 short policy documents (refunds, shipping, warranty…). Make two of them contradict each other on one point, and leave one question in your test set unanswerable from the corpus.
2. **Grounded answers with citations.**
   - Send the documents as `document` blocks with citations enabled.
   - Return the answer plus the cited text and document per claim.
   - When the corpus lacks the answer, the response must be "not found", never an answer from general knowledge (AP24).
3. **Structured output.**
   - Define a Go struct with its JSON schema: `answer`, `status` (`"answered" | "not_found" | "conflict"`), `citations[]` and `confidence_basis`.
   - Note that citations and `output_config.format` can't be combined in one request. Design around it: for example a two-step flow, or a strict tool for the final answer. Write down which you chose and why.
4. **Defensive parsing.**
   - Validate every response in code: schema, enum values, and that every citation points to a real document.
   - Write a fallback path for an unexpected free-text reply: detect it, log it, and return a safe error to the caller instead of crashing or passing garbage downstream.
5. **Full context or retrieval.** With a corpus of 10 documents, sending everything works. Estimate where that stops being sensible as the corpus grows to 10,000, using cost per question, latency and freshness. In `NOTES.md`, write when you'd switch to retrieving only the relevant passages.
6. **Boundary (2.2).** List what crosses your application boundary: user text, documents, the system prompt, and the output shown to users. Mark which are trusted. Note what changes if users can upload their own documents (this leads into lab 09).

## Acceptance criteria

- [ ] For every test question, the status is right: answered, not_found or conflict.
- [ ] No answer contains a claim without a citation.
- [ ] Malformed model output never reaches the caller unvalidated.
- [ ] `NOTES.md` covers the citations vs structured-output design decision, and the full-context vs retrieval threshold.

## Hints

- Docs: https://platform.claude.com/docs (citations, structured outputs, PDF support, long-context tips).

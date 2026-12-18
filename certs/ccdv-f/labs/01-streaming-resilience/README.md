# Lab 01: streaming and integration resilience

**Covers:** 2.1 Messages API mechanics · 2.4 integration resilience · 4.2 failure diagnosis · 5.1 generation mechanics

Build a small Go CLI, `ask`, that streams an answer to the terminal and survives the failures real integrations hit.

## Tasks

1. **Streaming done right.**
   - Stream a response with the Go SDK and print the text deltas as they arrive.
   - Treat `message_stop` as the end of the message, and read the stop reason from `message_delta`.
   - When the stop reason is `max_tokens`, print a visible "[truncated]" marker instead of presenting the answer as complete (AP15).
2. **Multiple content blocks.** Ask for something that produces thinking plus text, or text plus a tool call. Log every `content_block_start` and `content_block_stop` with its index, and show that one message can contain several blocks.
3. **Error-class matrix.** Write a table-driven Go test around your retry decision function. For each error, decide: retry with backoff, honor `retry-after`, fix the request, or fail fast. The cases:
   - 400 invalid request;
   - 401 authentication;
   - 403 permission;
   - 404;
   - 413 too large;
   - 429 rate limit;
   - 500 api_error;
   - 529 overloaded;
   - a client timeout.

   Use the SDK's typed errors (`errors.As` into `*anthropic.Error`, then switch on `StatusCode`). Never match error strings (AP16).
4. **SDK retries.** Find out what the SDK already retries by default, and how to configure it. Don't wrap a second retry loop around it without a reason.
5. **A stream that breaks mid-way.** Simulate a dropped connection mid-stream (for example by cancelling the context). Show that `ask` reports a partial answer as partial, and decide whether to retry the whole request.
6. **Files API.** Upload one PDF and one image with the Files API, and reference both by `file_id` in a request. Make two mistakes on purpose and record the error each one gives:
   - a wrong content-block type for the file's MIME type;
   - a deleted file ID.
7. **Non-determinism (5.1).** Send the same prompt 5 times. Note what varies, and why current models reject sampling parameters. Change the effort level, and note what changes in usage and output.

## Acceptance criteria

- [ ] `go test ./01-streaming-resilience/...` passes, and covers every row of the error matrix.
- [ ] A truncated answer is always flagged as truncated.
- [ ] `NOTES.md` covers, one paragraph each:
  - why `content_block_stop` isn't the end;
  - which errors are retryable;
  - what the SDK retries for you.

## Hints

- Docs: https://platform.claude.com/docs (streaming messages, errors, Files API, stop reasons).
- Go SDK: `client.Messages.NewStreaming`, plus the event accumulation helpers in the SDK's `examples/`.

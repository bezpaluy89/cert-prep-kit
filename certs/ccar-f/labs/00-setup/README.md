# Lab 00: setup and first request

**Goal:** a working Go setup that can call the Claude API, and a first look at the response object.

All Go labs share one module, `certs/ccar-f/labs/go.mod`, with the official SDK `github.com/anthropics/anthropic-sdk-go/v2`. Run them from `certs/ccar-f/labs` with `go run ./<lab-dir>`.

## Steps

1. **Dependencies:**
   ```bash
   cd certs/ccar-f/labs
   go mod download
   ```
2. **Credentials.** The easiest way is the browser sign-in with the `ant` CLI: run `ant auth login`. It uses a Claude Console account, which is separate from claude.ai, and the SDK picks it up without an API key.
   - The alternative is to create an API key in the Claude Console and `export ANTHROPIC_API_KEY=...`.
   - If Claude Code warns that its own `/login` is expiring, run `/login` there first. Otherwise Claude Code may switch to the Console sign-in and bill the Console organization.
3. **First request.** Create `00-setup/main.go` that:
   - sends one user message to the model `claude-opus-5-5` with `client.Messages.New`;
   - prints `resp.StopReason`, `resp.Usage.InputTokens`, `resp.Usage.OutputTokens`, and the text of every `anthropic.TextBlock` (type-switch on `block.AsAny()`).
4. **Observe stop reasons.** Run it again with `MaxTokens: 20` and a request for a long answer. Note the different stop reason.
5. **Read** the API docs pages for Messages, and the "Handling stop reasons" section: https://platform.claude.com/docs. For Go specifics, see the SDK README and `examples/` at https://github.com/anthropics/anthropic-sdk-go

## Acceptance criteria

- [ ] `go run ./00-setup` prints the stop reason, the usage and the text.
- [ ] You can explain the difference between `end_turn` and `max_tokens`. You know that `tool_use` and `refusal` also exist and what each means.
- [ ] You know roughly what one run cost, using the token counts and the model price.

## Hints

- Read content blocks by type. Don't assume `Content[0]` is text.
- Pass the model as a plain string. The SDK's typed model constants can lag behind new models.
- Current models reject `temperature`, `top_p` and `top_k`. Leave them out.

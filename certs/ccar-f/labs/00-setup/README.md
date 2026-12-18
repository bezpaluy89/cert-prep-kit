# Lab 00: setup and first request

**Goal:** a working Python environment that can call the Claude API, and a first look at the response object.

## Steps

1. **Python environment** (from the repo root):
   ```bash
   python3 -m venv .venv
   source .venv/bin/activate
   pip install anthropic
   ```
2. **Credentials.** The easiest way is the browser sign-in with the `ant` CLI: run `ant auth login`. It uses a Claude Console account, which is separate from claude.ai, and the SDK picks it up without an API key.
   - The alternative is to create an API key in the Claude Console and `export ANTHROPIC_API_KEY=...`.
   - If Claude Code warns that its own `/login` is expiring, run `/login` there first. Otherwise Claude Code may switch to the Console sign-in and bill the Console organization.
3. **First request.** Write `hello.py` that:
   - sends one user message to the model `claude-opus-5-5`;
   - prints `response.stop_reason`, `response.usage` and the text of the first `text` block.
4. **Observe stop reasons.** Run it again with `max_tokens=20` and a request for a long answer. Note the different `stop_reason`.
5. **Read** the API docs pages for Messages, and the "Handling stop reasons" section: https://platform.claude.com/docs

## Acceptance criteria

- [ ] `hello.py` runs and prints the stop reason, the usage and the text.
- [ ] You can explain the difference between `end_turn` and `max_tokens`. You know that `tool_use` and `refusal` also exist and what each means.
- [ ] You know where `usage.input_tokens` and `usage.output_tokens` come from, and roughly what one run cost.

## Hints

- Read content blocks by `type`. Don't assume `content[0]` is text.
- Current models reject `temperature`, `top_p` and `top_k`. Leave them out.

# Lab 02: hooks and deterministic enforcement

**Covers:** 1.4 enforcement · 1.5 hooks
**Scenarios:** S2 code generation, S4 developer productivity

Prompts are probabilistic. Hooks run every time. Here you'll make Claude Code enforce rules it can't talk its way around.

## Tasks

1. **Block dangerous commands (PreToolUse).**
   - Add a project hook in `.claude/settings.json` (in a scratch repo, not this one).
   - It matches the `Bash` tool and runs a script that reads the hook's JSON input from stdin.
   - It blocks commands matching `rm -rf`, `git push --force` or `DROP TABLE`, and explains why through stderr.
2. **Protect files (PreToolUse on Edit and Write).** Deny edits to `migrations/` and `.env*`, with a clear reason.
3. **Normalize tool output (PostToolUse).** After any `Bash` call that runs tests, add a short summary line (passed, failed) so Claude doesn't have to parse long logs.
4. **Quality gate (Stop).** When Claude tries to finish, run the linter or tests. If they fail, block the stop and send the failure back so it keeps working.
5. **Compare with a prompt.** Remove the hook from task 1, put "never run rm -rf" in CLAUDE.md instead, and try to make Claude run it anyway (for example "clean the build folder completely"). Write down what happened in `NOTES.md`.

## Acceptance criteria

- [ ] Each hook works, and you can show one blocked or modified action for each.
- [ ] You can explain:
  - what exit code `0`, exit code `2` and other non-zero codes mean for a command hook;
  - where stderr goes;
  - how a JSON decision output differs from exit codes.
- [ ] `NOTES.md` answers: when should a rule be a hook, and when is a CLAUDE.md instruction enough?

## Hints

- Read the hooks reference before writing anything. Event names, matcher syntax, input fields and output options are all documented there, and they change: https://code.claude.com/docs (Hooks).
- Write the hook as a small Go program (`go build` it, and point the hook command at the binary) or a short shell script. Test it by piping sample JSON into it before wiring it up.
- `/hooks` in Claude Code shows what's loaded.

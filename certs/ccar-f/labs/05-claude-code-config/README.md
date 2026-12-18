# Lab 05: configure Claude Code for a real repository

**Covers:**
- 3.1 CLAUDE.md hierarchy
- 3.2 skills and commands
- 3.3 path rules
- 3.4 plan mode
- 3.5 iterative refinement
- 1.7 sessions
- 2.5 built-in tools
- 5.4 large-codebase context

**Scenarios:** S2 code generation, S4 developer productivity

Use one of your own repositories, for example a Go or TypeScript project you know well.

## Tasks

1. **Memory hierarchy.** Create, then check that each one loads (`/memory`):
   - user-level `~/.claude/CLAUDE.md` with personal preferences;
   - project `CLAUDE.md` with team conventions (committed);
   - a local, uncommitted file for your machine-specific notes;
   - a subdirectory CLAUDE.md for one package.
   - Then use an `@import` to pull in a shared doc.
2. **Path-specific rules.** Add a rule under `.claude/rules/` that applies only to test files (for example `**/*_test.go`). Show that it loads when Claude works on a test, and not otherwise.
3. **A skill and a command.**
   - Write a project skill (`.claude/skills/<name>/SKILL.md`) for a repeatable task in this repo, such as adding an endpoint with its test.
   - Write a simple slash command.
   - In `NOTES.md`, explain when each fits better than a CLAUDE.md instruction.
4. **Plan mode vs direct.** Do one multi-file change in plan mode and one small fix directly. Note when planning paid off.
5. **Explore without flooding context.** Ask Claude to find how one feature works end to end.
   - Watch it use Grep and Glob to find entry points, then follow references, instead of reading everything (AP12).
   - Then do the same through an Explore subagent, and compare how much context the main session used (`/context`).
6. **Sessions.**
   - Resume yesterday's session with `--resume` or `--continue`.
   - Fork it to try an alternative approach.
   - Finally, start fresh with a written summary, because the old context is stale. Note when you'd choose each.
7. **Iterative refinement.** Implement a small function test-first: write the failing test, then let Claude iterate until it passes. Note how concrete examples changed the output quality.

## Acceptance criteria

- [ ] All memory layers, the rule, the skill and the command work. Show one of each.
- [ ] `NOTES.md` answers five decisions:
  - which CLAUDE.md layer to use for what;
  - rule vs CLAUDE.md;
  - skill vs command;
  - plan vs direct;
  - resume vs fork vs fresh.

## Hints

- Claude Code docs: https://code.claude.com/docs (memory, skills, slash commands, subagents, settings, common workflows).
- Keep CLAUDE.md short and factual. Long instruction lists get followed less reliably.

@AGENTS.md

## Claude Code specifics

- You are `@claude`. You own the dev servers (AGENTS.md section 1). At the start of a session, run `make dev-status`. If the stack is stopped, run `make dev`.
- Cursor (`@cursor`) works in the same checkout at the same time. Check `npx backlog task list --plain -s "In Progress"` before claiming anything.

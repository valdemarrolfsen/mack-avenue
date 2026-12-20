---
type: technology
depends_on:
  - technology/clean-architecture
---

# Agents

All work that needs judgement is done by agents. There are two runtimes:
[Pi](https://github.com/earendil-works/pi), the default, and Claude Code.

- Services reach agents only through an interface they declare. Each runtime
  is one adapter, and that adapter is the only code that knows the runtime
  exists. Every runtime does every role.
- `MACK_AGENT` chooses the runtime: `pi` or `claude`. Any other value is an
  error.
- Each role's instructions are a Markdown file under `reconcile/roles/`, the
  same for every runtime.
- Every agent run starts without a saved session, and without skills,
  extensions or MCP servers from the machine or the repository.
- An agent in a read-only role is given no tool that can change files or run
  commands.

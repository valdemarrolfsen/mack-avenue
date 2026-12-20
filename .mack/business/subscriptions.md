---
type: business
depends_on:
  - technology/agents
---

# Personal subscriptions

People can run the factory on the subscription they already pay for, without
an API key.

- Claude is supported: with the Claude Code runtime and a
  `CLAUDE_CODE_OAUTH_TOKEN`, which a person makes with `claude setup-token`,
  runs use that person's Claude subscription.
- When a subscription token is set, an `ANTHROPIC_API_KEY` that is also set is
  not used, so a run is never billed to the key by accident.
- The factory never prints a token and never writes one to a file.
- The README explains how to connect a subscription, locally and on GitHub.

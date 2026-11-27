---
depends_on:
  - business/reconcile
  - business/subscriptions
---

# Delivery on GitHub

In a GitHub repository the factory runs as a workflow.

- A push to `main` that changes a rule reconciles against the commit `main`
  was at before the push.
- The workflow can also be started by hand to reconcile every rule.
- The repository chooses the runtime with a `MACK_AGENT` variable and gives
  it credentials as secrets: `ANTHROPIC_API_KEY`, or `CLAUDE_CODE_OAUTH_TOKEN`
  for a Claude subscription. The workflow installs only the chosen runtime.
- What the factory changed is delivered as a pull request, never pushed to
  `main`. The pull request names each rule that was reconciled and its
  outcome.
- If a rule is left unmet the workflow fails and opens no pull request.

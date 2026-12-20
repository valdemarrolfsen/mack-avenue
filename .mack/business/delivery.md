---
type: business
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
- Agents, and the code they wrote, run in a job that can only read the
  repository. It runs `make check` after reconciling and hands the change
  over as a patch. A second job, in which no agent and none of their code
  runs, applies the patch to a fresh checkout and is the only one with a
  token that can write.
- What the factory changed is delivered as a pull request, never pushed to
  `main` directly. The pull request shows each rule's outcome, the builders'
  summaries, the review, and whether reconciling and the checks succeeded.
- When reconciling succeeded and the checks pass, the factory merges the pull
  request itself. Nobody has to do anything after merging a rule.
- Otherwise the pull request stays open for a person and the workflow fails.
- A change that touches `.mack/` or `.github/` is never delivered.

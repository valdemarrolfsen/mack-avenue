---
type: business
depends_on:
  - business/rules
  - technology/agents
---

# Reconciling

Reconciling makes the code meet rules.

- Given a base revision, the rules to reconcile are those added or modified
  since it, plus every rule that depends on one of them, directly or
  indirectly. Without a base revision, every rule is reconciled.
- Rules are reconciled one at a time, each after the rules it depends on.
- For each rule an auditor judges whether the code meets it. The auditor is
  read-only. If the rule is met, nothing else happens for that rule.
- Otherwise a builder changes the code, and a fresh auditor judges again. The
  builder gets at most two attempts per rule.
- A rule that is still unmet after that is reported with the auditor's
  findings, and the run fails.
- When every rule is met and a builder changed code, a reviewer judges the
  whole change once. The reviewer is read-only and is given the rules that
  were built and the complete change as a patch, new files included and
  `.mack/` excluded. Its instructions say what makes a change unsafe to merge
  without a person reading it.
- A change larger than 100,000 bytes is not sent to a reviewer and counts as
  rejected.
- A run succeeds only when every rule is met and the reviewer, if there was
  one, approved.

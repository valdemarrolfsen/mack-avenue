---
type: design
depends_on:
  - business/reconcile
  - hosted/service
---

# Command line

`mack` is the command-line port. It works on the repository in the current
directory.

- `mack validate` checks the rule graph and prints how many rules there are.
- `mack graph` prints one rule ID per line, each after the rules it depends
  on, followed by ` <- ` and its dependencies when it has any.
- `mack graph --mermaid` prints the graph as a Mermaid flowchart instead.
- `mack reconcile [--base <ref>]` prints one line per rule: its outcome
  (`met`, `built` or `unmet`) and its ID. A built rule is followed by the
  builder's summary and an unmet rule by the auditor's findings. When there
  was a review, the last line is `review approved`, or `review rejected`
  followed by the reviewer's findings.
- `mack serve` starts the hosted service and runs until it is stopped.
- Results go to standard output; progress and errors go to standard error.
  Output is plain text without colour.
- The exit code is 0 on success, 1 when a rule is unmet, the review was
  rejected or the command failed, and 2 for wrong usage, which also prints
  the usage text.

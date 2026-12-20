# Rules

These are the rules this repository must meet. People change the rules; the
factory changes the code.

A rule is a Markdown file anywhere under `.mack/`. Arrange them however suits
the project: by type, by feature, by team, nested or flat. A rule's ID is its
path without `.md`, so `.mack/payments/refunds/limits.md` is
`payments/refunds/limits`. `README.md` files are not rules.

Each rule starts with front matter that gives its type, and names the rules it
builds on:

```markdown
---
type: business
depends_on:
  - technology/go
---

# The rule's title

What must hold, stated so that someone reading the code can check it.
```

The type is `technology`, `business` or `design`. The edges make the rules a
graph. When a rule changes, the factory reconciles that rule and every rule
that depends on it.

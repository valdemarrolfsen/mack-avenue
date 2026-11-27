# Rules

These are the rules this repository must meet. People change the rules; the
factory changes the code.

A rule is a Markdown file at `.mack/<type>/<name>.md`, where the type is
`technology`, `business` or `design`. Its ID is `<type>/<name>`. A rule that
builds on other rules names them in front matter:

```markdown
---
depends_on:
  - technology/go
---

# The rule's title

What must hold, stated so that someone reading the code can check it.
```

The edges make the rules a graph. When a rule changes, the factory reconciles
that rule and every rule that depends on it.

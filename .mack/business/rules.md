---
type: business
---

# Rules are the only thing people write

People describe what a repository should be as rules. The factory's job is to
make the code meet them.

- A rule is a Markdown file anywhere under `.mack/`. People lay the rules
  out in whatever directories suit them, nested as deep as they like; the
  layout carries no meaning.
- A rule's ID is its path under `.mack/` without `.md`: the file
  `.mack/payments/refunds/limits.md` is the rule `payments/refunds/limits`.
- Files named `README.md` and files that are not Markdown are not rules and
  are ignored.
- A rule starts with YAML front matter. `type` is required and is
  `technology`, `business` or `design`. `depends_on` may list the IDs of the
  rules it builds on. A missing or unknown type, or any other key, is an
  error that names the file.
- The rules must form a graph without cycles in which every dependency exists.
- The factory never changes anything under `.mack/`. A run in which an agent
  changed a rule fails.

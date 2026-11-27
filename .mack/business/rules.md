# Rules are the only thing people write

People describe what a repository should be as rules. The factory's job is to
make the code meet them.

- A rule is a Markdown file at `.mack/<type>/<name>.md`. The type is
  `technology`, `business` or `design`; any other directory is an error. The
  rule's ID is `<type>/<name>`.
- A rule may list the IDs of the rules it builds on under `depends_on` in YAML
  front matter. Unknown front matter keys are an error.
- The rules must form a graph without cycles in which every dependency exists.
- The factory never changes anything under `.mack/`. A run in which an agent
  changed a rule fails.

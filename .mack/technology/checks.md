---
type: technology
depends_on:
  - technology/go
---

# Checks

`make check` verifies the repository: formatting, `go vet`, the tests, and
that the rules in `.mack/` form a valid graph. CI runs it on every pull
request and on every push to `main`.

Every behaviour of a service and of an adapter is covered by a test that runs
without network access and without a real agent.

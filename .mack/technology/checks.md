---
type: technology
depends_on:
  - technology/go
---

# Checks

`make check` verifies the repository: formatting, `go vet`, the tests, and
that the rules in `.mack/` form a valid graph. CI runs it on every pull
request and on every push to `main`.

Tests run without network access and without a real agent.

Every exported function and method of a service and of an adapter is
exercised by at least one test, and so is each decision that a rule
describes. A branch that only passes on an error from something it called
needs no test of its own.

A test's result never depends on timing. A test that involves several
goroutines waits for everything it then asserts on, instead of assuming the
order in which they finish.

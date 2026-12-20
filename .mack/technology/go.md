---
type: technology
---

# Go

The factory is written in Go and builds into one binary named `mack`.

- Prefer the standard library. Each third-party dependency in `go.mod` must be
  needed by code that is in use.
- Code is formatted with `gofmt`.

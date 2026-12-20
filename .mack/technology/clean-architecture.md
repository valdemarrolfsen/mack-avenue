---
type: technology
depends_on:
  - technology/go
---

# Clean architecture

The layout follows [go-clean-arch](https://github.com/bxcodec/go-clean-arch):

- `domain/` holds the models. It imports nothing else from this module.
- Each service is a package at the top level, such as `reconcile/`. A service
  imports `domain/` and nothing under `internal/`.
- A service declares the interfaces it needs from the outside world itself,
  on the consuming side.
- `internal/` holds the adapters: what implements those interfaces, and the
  ports people and systems use to reach the services. An adapter imports no
  other adapter.
- `app/main.go` is the only place that constructs adapters and hands them to
  services.

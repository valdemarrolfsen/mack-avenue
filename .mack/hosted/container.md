---
type: technology
depends_on:
  - hosted/service
  - technology/agents
---

# Container image

The factory ships as a container image so that it can be hosted anywhere
containers run.

- A `Dockerfile` at the root of the repository builds the image in two
  stages: one compiles `mack`, the other is what runs.
- The image that runs contains `mack`, git, make, and both agent runtimes
  installed from npm at pinned versions: Pi
  (`@earendil-works/pi-coding-agent`) and Claude Code
  (`@anthropic-ai/claude-code`).
- It runs as a user that is not root, with a home directory that user can
  write to.
- Its entrypoint is `mack` and its default command is `serve`, so the same
  image also runs `mack reconcile` on a mounted repository.
- A `.dockerignore` keeps `.git` and `bin/` out of the build context.
- `make image` builds the image and tags it `mack-avenue`.
- The README explains how to build and run the image, which environment
  variables the service reads, and how to point a GitHub webhook at it.

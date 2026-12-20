---
type: business
depends_on:
  - business/reconcile
  - business/subscriptions
---

# A hosted run

Besides working on the repository in the current directory, the factory can
do a whole run on a GitHub repository by itself: fetch it, reconcile, check,
and deliver the result. A run is given a repository (`owner/name`), the
commit to work on and the commit to compare the rules against.

- The factory reaches GitHub with the token in `MACK_GITHUB_TOKEN`, through
  one adapter. That adapter is the only code that knows GitHub's API, and it
  uses only the standard library.
- The run clones the repository at the commit into a new temporary directory
  and reconciles there against the base commit. Every directory a run made is
  removed when the run ends, whatever the outcome.
- After reconciling, the run executes the check command in that directory:
  the value of `MACK_CHECK_COMMAND`, or `make check` when it is not set.
- Agents and the check command never receive `MACK_GITHUB_TOKEN` or
  `MACK_WEBHOOK_SECRET` in their environment, and the directory they work in
  holds no credential: not in its git configuration and not in a remote URL.
- Agents can change that directory's git configuration, and git runs
  programs that its configuration names. So every command the factory itself
  runs in that directory, git included, also runs without
  `MACK_GITHUB_TOKEN` and `MACK_WEBHOOK_SECRET` in its environment. Only
  cloning it may use the token.
- The change is taken from that directory as a patch, new files included, and
  applied to a second, fresh clone. Only that clone is pushed.
- A change that touches `.mack/` or `.github/`, also by moving a file out of
  them, is never delivered, and the run fails.
- Otherwise the change is committed on the branch `mack/<first 12 characters
  of the commit>`, pushed, and opened as a pull request against the
  repository's default branch. The pull request shows the same outcome that
  `mack reconcile` prints, and whether reconciling and the checks succeeded.
- When reconciling succeeded and the checks pass, the run squash-merges the
  pull request and deletes the branch. Otherwise the pull request stays open
  for a person and the run fails.
- A run that changed nothing opens no pull request. It succeeds only when
  reconciling and the checks succeeded.
- The token is never printed, logged or put in a pull request.

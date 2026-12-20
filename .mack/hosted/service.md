---
type: business
depends_on:
  - hosted/run
---

# The hosted service

`mack serve` runs the factory as a long-running service that GitHub calls
when a repository changes, so that no workflow is needed in that repository.

- It listens for HTTP on the port in `PORT`, or 8080 when that is not set.
- `GET /healthz` answers 200.
- It refuses to start, with a message naming what is missing, unless
  `MACK_WEBHOOK_SECRET`, `MACK_GITHUB_TOKEN` and `MACK_REPOSITORIES` are set.
  `MACK_REPOSITORIES` is a comma-separated list of the `owner/name`
  repositories it serves.
- `POST /webhooks/github` receives GitHub webhooks. A request whose
  `X-Hub-Signature-256` header is not the HMAC-SHA256 of the body under
  `MACK_WEBHOOK_SECRET` is answered 401 and nothing else happens. Signatures
  are compared in constant time.
- A `push` event starts a hosted run when all of these hold: the repository
  is one it serves, the push is to that repository's default branch, the push
  did not create the branch, and one of its commits added or modified a file
  under `.mack/`. The run works on the commit after the push and compares the
  rules against the commit before it.
- Such a request is answered 202 at once; the run happens in the background.
  Every other signed request is answered 204 and ignored.
- Runs for one repository happen one at a time, in the order their pushes
  arrived. Runs for different repositories do not wait for each other.
- Each run's start, outcome and any error are logged to standard error with
  the repository and commit.
- The service keeps nothing between runs. A run that is waiting or under way
  when the service stops is lost; that is accepted.
- On an interrupt or termination signal it stops accepting requests and
  exits.

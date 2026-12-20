# mack-avenue

A software factory driven by rules. People write rules about what a repository
should be; the factory changes the code until the rules hold.

This repository is built that way too. Its rules are in [`.mack/`](.mack), and
a change to one of them is all it takes to change the factory.

## Rules

A rule is a Markdown file anywhere under `.mack/`. Lay them out however suits
the project: by type, by feature, nested or flat. A rule's ID is its path
without `.md`. Its front matter gives its type:

| Type         | What it says                                      |
| ------------ | ------------------------------------------------- |
| `technology` | How the code is built: language, layout, checks.  |
| `business`   | What the product does.                            |
| `design`     | How it looks and reads to the people who use it.  |

A rule can build on other rules, which makes the rules a graph:

```markdown
---
type: design
depends_on:
  - business/reconcile
---

# Command line

`mack graph` prints one rule ID per line ...
```

The factory stores nothing of its own. The rules and the code live in the same
git repository, and git history is the record of what changed.

## How it works

When a rule changes, the factory reconciles that rule and every rule that
depends on it, dependencies first. For each rule:

1. An **auditor** reads the code and judges whether it meets the rule. It has
   no tool that can change anything.
2. If it does not, a **builder** changes the code.
3. A fresh auditor judges again. The builder gets two attempts.

When every rule is met, a **reviewer** that has seen none of the work reads
the whole change and decides whether it is safe to merge without a person
reading it.

All three roles are agents, each run in a clean context. Their instructions
are the Markdown files in [`reconcile/roles/`](reconcile/roles). Agents never
edit `.mack/`: a run in which one did fails.

Agents run on [Pi](https://github.com/earendil-works/pi) by default, with any
model provider Pi supports, or on Claude Code, which lets you use your own
Claude subscription.

## Running it

You need Go, git and one agent runtime:

| Runtime     | `MACK_AGENT` | Install                                                  | Credentials                                    |
| ----------- | ------------ | -------------------------------------------------------- | ---------------------------------------------- |
| Pi          | `pi`         | `npm install --global @earendil-works/pi-coding-agent`   | A provider key such as `ANTHROPIC_API_KEY`.    |
| Claude Code | `claude`     | `npm install --global @anthropic-ai/claude-code`         | Your Claude subscription, or an API key.       |

To use your Claude subscription, run `claude setup-token` once and keep the
token it prints in `CLAUDE_CODE_OAUTH_TOKEN`, or just sign in to Claude Code on
your own machine. When that token is set, `mack` leaves `ANTHROPIC_API_KEY`
out of the run so it is not billed to the key.

```sh
make build

bin/mack validate                # check the rule graph
bin/mack graph                   # list the rules, dependencies first
bin/mack reconcile --base main   # meet the rules changed since main
bin/mack reconcile               # meet every rule
bin/mack run owner/name <commit> <base>   # a whole run on a GitHub repository
```

`mack` works on the repository in the current directory and leaves what it
changed in the working tree. `MACK_MODEL` chooses the model in the runtime's
own terms: a Pi model pattern such as `anthropic/claude-sonnet-4-5`, or a
Claude Code name such as `sonnet`. `MACK_PI_BIN` and `MACK_CLAUDE_BIN` point
at a different executable.

### A hosted run

`mack run owner/name <commit> <base>` clones the repository at `<commit>` into
a temporary directory, reconciles against `<base>`, runs the check command
(`MACK_CHECK_COMMAND`, `make check` by default), and delivers the change as a
pull request on the branch `mack/<first 12 characters of the commit>`. When
reconciling succeeded and the checks pass, it squash-merges the pull request
and deletes the branch; otherwise the pull request stays open and the run
fails. It needs `MACK_GITHUB_TOKEN`, a token that can push and open pull
requests. Agents and the check command never receive `MACK_GITHUB_TOKEN` or
`MACK_WEBHOOK_SECRET`, and the directory they work in holds no credential. A
change that touches `.mack/` or `.github/` is never delivered. Every
directory a run made is removed when it ends.

### As a container

The factory ships as a container image, so it can be hosted anywhere
containers run. It holds `mack`, git, make, Pi and Claude Code, and runs as a
user that is not root.

```sh
make image                       # builds and tags mack-avenue
docker run --rm -p 8080:8080 \
  -e MACK_WEBHOOK_SECRET=... -e MACK_GITHUB_TOKEN=... \
  -e MACK_REPOSITORIES=owner/name,owner/other \
  -e ANTHROPIC_API_KEY=... \
  mack-avenue                    # runs `mack serve`
docker run --rm -v "$PWD:/work" -w /work mack-avenue reconcile --base main
```

The service reads these environment variables:

- `MACK_WEBHOOK_SECRET`, `MACK_GITHUB_TOKEN` and `MACK_REPOSITORIES` (a
  comma-separated list of `owner/name`) are required; it refuses to start
  without them;
- `PORT` is the port it listens on, 8080 by default;
- `MACK_AGENT`, `MACK_MODEL`, `MACK_CHECK_COMMAND`, and the agent
  credentials (`ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN`) as above.

To point GitHub at it, add a webhook to each repository: payload URL
`https://<your-host>/webhooks/github`, content type `application/json`, the
secret set to `MACK_WEBHOOK_SECRET`, and the `push` event. `GET /healthz`
answers 200 for health checks.

### On GitHub

[`.github/workflows/mack.yml`](.github/workflows/mack.yml) runs the factory
when a push to `main` changes a rule. It opens a pull request with what it
changed and, when every rule is met, the reviewer approved and `make check`
passes, merges it. Merging a rule is the last thing a person has to do.
Otherwise the pull request stays open and the run fails. Starting the workflow
by hand reconciles every rule. It needs:

- credentials, as repository secrets. For a Claude subscription: set the
  repository variable `MACK_AGENT` to `claude` and the secret
  `CLAUDE_CODE_OAUTH_TOKEN` to what `claude setup-token` prints. For an API
  key: the secret `ANTHROPIC_API_KEY`, with either runtime. A token is its
  owner's account, so use this in repositories where you trust everyone who
  can change workflows;
- optionally a `MACK_MODEL` repository variable;
- **Settings → Actions → General → Allow GitHub Actions to create and approve
  pull requests**.

The agents run in a job that can only read the repository; a second job
applies their patch and holds the token that can write. The checks run inside
the workflow, because pull requests opened with the workflow's own token do
not start other workflows. If `main` is protected, allow the workflow to
merge, or the pull requests will wait for a person.

## Layout

The code follows [go-clean-arch](https://github.com/bxcodec/go-clean-arch):

| Path                      | What it holds                                                  |
| ------------------------- | -------------------------------------------------------------- |
| `domain/`                 | Rules, the rule graph and agent tasks. Imports nothing else.   |
| `reconcile/`              | The service, the interfaces it needs, and the agent roles.     |
| `internal/repository/fs/` | Reads rules from `.mack/`.                                     |
| `internal/git/`           | Finds what changed since a revision.                           |
| `internal/pi/`            | Runs agent tasks with Pi.                                      |
| `internal/claude/`        | Runs agent tasks with Claude Code.                             |
| `internal/cli/`           | The command-line port.                                         |
| `app/main.go`             | Wires the adapters to the service.                             |

## Contributing

Change a rule, not the code. Open a pull request that edits or adds a file in
`.mack/`; once it is merged the factory makes the code follow and merges that
too. `make check` runs what CI runs.

MIT licensed; see [LICENSE](LICENSE).

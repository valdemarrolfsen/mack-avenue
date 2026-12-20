// Command mack is the factory. This file is the composition root: it is the
// only place that knows which adapters stand behind the service's ports.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/valdemarrolfsen/mack-avenue/hosted"
	"github.com/valdemarrolfsen/mack-avenue/internal/claude"
	"github.com/valdemarrolfsen/mack-avenue/internal/cli"
	"github.com/valdemarrolfsen/mack-avenue/internal/git"
	"github.com/valdemarrolfsen/mack-avenue/internal/github"
	"github.com/valdemarrolfsen/mack-avenue/internal/pi"
	"github.com/valdemarrolfsen/mack-avenue/internal/repository/fs"
	"github.com/valdemarrolfsen/mack-avenue/internal/shell"
	"github.com/valdemarrolfsen/mack-avenue/reconcile"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The factory works on the repository it is run in.
	svc, err := newReconciler(".", os.Environ())
	if err != nil {
		fmt.Fprintf(os.Stderr, "mack: %v\n", err)
		os.Exit(1)
	}

	// Agents and checks never see the factory's own secrets.
	env := withoutSecrets(os.Environ())
	token := os.Getenv("MACK_GITHUB_TOKEN")
	runner := &hosted.Service{
		GitHub: &github.Client{Token: token},
		Git:    &git.Remote{Token: token},
		Reconciler: func(dir string) hosted.Reconciler {
			r, err := newReconciler(dir, env)
			if err != nil {
				return failing{err}
			}
			return r
		},
		Checker:      &shell.Checker{Env: env, Log: os.Stderr},
		CheckCommand: os.Getenv("MACK_CHECK_COMMAND"),
	}

	guard := &guarded{runner: runner, token: token}
	srv := &server{getenv: os.Getenv, run: guard.Run, log: os.Stderr}
	os.Exit(cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, svc, guard, srv))
}

// newReconciler builds the reconcile service for the repository in dir, with
// agents that run in env.
func newReconciler(dir string, env []string) (*reconcile.Service, error) {
	model := os.Getenv("MACK_MODEL")
	var agent reconcile.Agent
	switch runtime := cmp.Or(os.Getenv("MACK_AGENT"), "pi"); runtime {
	case "pi":
		agent = &pi.Agent{Bin: cmp.Or(os.Getenv("MACK_PI_BIN"), "pi"), Model: model, Dir: dir, Env: env, Log: os.Stderr}
	case "claude":
		agent = &claude.Agent{Bin: cmp.Or(os.Getenv("MACK_CLAUDE_BIN"), "claude"), Model: model, Dir: dir, Env: env, Log: os.Stderr}
	default:
		return nil, fmt.Errorf("MACK_AGENT is %q; use pi or claude", runtime)
	}
	return reconcile.NewService(fs.NewRuleRepository(dir), git.NewChanges(dir), agent), nil
}

// withoutSecrets drops the variables that only the factory itself may hold.
func withoutSecrets(env []string) []string {
	var out []string
	for _, kv := range env {
		if strings.HasPrefix(kv, "MACK_GITHUB_TOKEN=") || strings.HasPrefix(kv, "MACK_WEBHOOK_SECRET=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// failing is a reconciler that cannot be built.
type failing struct{ err error }

func (f failing) Reconcile(context.Context, string) (reconcile.Outcome, error) {
	return reconcile.Outcome{}, f.err
}

// guarded refuses a hosted run without a token.
type guarded struct {
	runner *hosted.Service
	token  string
}

func (g *guarded) Run(ctx context.Context, repo, commit, base string) (string, error) {
	if g.token == "" {
		return "", errors.New("MACK_GITHUB_TOKEN is not set")
	}
	return g.runner.Run(ctx, repo, commit, base)
}

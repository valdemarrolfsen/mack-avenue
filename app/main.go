// Command mack is the factory. This file is the composition root: it is the
// only place that knows which adapters stand behind the service's ports.
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/valdemarrolfsen/mack-avenue/internal/claude"
	"github.com/valdemarrolfsen/mack-avenue/internal/cli"
	"github.com/valdemarrolfsen/mack-avenue/internal/git"
	"github.com/valdemarrolfsen/mack-avenue/internal/pi"
	"github.com/valdemarrolfsen/mack-avenue/internal/repository/fs"
	"github.com/valdemarrolfsen/mack-avenue/reconcile"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// The factory works on the repository it is run in.
	const dir = "."
	model := os.Getenv("MACK_MODEL")

	var agent reconcile.Agent
	switch runtime := cmp.Or(os.Getenv("MACK_AGENT"), "pi"); runtime {
	case "pi":
		agent = &pi.Agent{Bin: cmp.Or(os.Getenv("MACK_PI_BIN"), "pi"), Model: model, Dir: dir, Log: os.Stderr}
	case "claude":
		agent = &claude.Agent{Bin: cmp.Or(os.Getenv("MACK_CLAUDE_BIN"), "claude"), Model: model, Dir: dir, Env: os.Environ(), Log: os.Stderr}
	default:
		fmt.Fprintf(os.Stderr, "mack: MACK_AGENT is %q; use pi or claude\n", runtime)
		os.Exit(2)
	}
	svc := reconcile.NewService(fs.NewRuleRepository(dir), git.NewChanges(dir), agent)

	os.Exit(cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, svc))
}

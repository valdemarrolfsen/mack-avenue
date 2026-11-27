// Package cli is the command-line port of the factory.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/valdemarrolfsen/mack-avenue/domain"
	"github.com/valdemarrolfsen/mack-avenue/reconcile"
)

const usage = `mack keeps a repository's code in line with the rules in .mack/.

Usage:
  mack validate                  Check that the rules form a valid graph
  mack graph                     List the rules, each after the rules it builds on
  mack reconcile [--base <ref>]  Make the code meet the rules changed since <ref>
                                 and the rules that depend on them; without
                                 --base, every rule
`

// Service is what the CLI needs from the factory.
type Service interface {
	Graph(ctx context.Context) (*domain.Graph, error)
	Reconcile(ctx context.Context, base string) ([]reconcile.Result, error)
}

// Run executes one command and returns the process exit code: 0 when all is
// well, 1 when a rule is unmet or the command failed, 2 for wrong usage.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer, svc Service) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "validate":
		graph, err := svc.Graph(ctx)
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintf(stdout, "%d rules, no problems\n", len(graph.Rules()))
		return 0

	case "graph":
		graph, err := svc.Graph(ctx)
		if err != nil {
			return fail(stderr, err)
		}
		for _, rule := range graph.Rules() {
			line := rule.ID
			if len(rule.DependsOn) > 0 {
				line += " <- " + strings.Join(rule.DependsOn, ", ")
			}
			fmt.Fprintln(stdout, line)
		}
		return 0

	case "reconcile":
		flags := flag.NewFlagSet("reconcile", flag.ContinueOnError)
		flags.SetOutput(stderr)
		base := flags.String("base", "", "git revision to compare the rules against")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		results, err := svc.Reconcile(ctx, *base)
		code := 0
		for _, r := range results {
			fmt.Fprintf(stdout, "%-5s  %s\n", r.Status, r.Rule)
			if r.Status == reconcile.Unmet {
				code = 1
				fmt.Fprintf(stdout, "\n%s\n\n", r.Detail)
			}
		}
		if err != nil {
			return fail(stderr, err)
		}
		if len(results) == 0 {
			fmt.Fprintln(stdout, "no rules changed")
		}
		return code

	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "mack: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "mack: %v\n", err)
	return 1
}

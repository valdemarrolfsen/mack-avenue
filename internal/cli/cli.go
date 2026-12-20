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
  mack graph [--mermaid]         List the rules, each after the rules it builds on,
                                 or print them as a Mermaid flowchart
  mack reconcile [--base <ref>]  Make the code meet the rules changed since <ref>
                                 and the rules that depend on them; without
                                 --base, every rule. Exits 0 only when every
                                 rule is met and a reviewer approved what changed
  mack run <owner/name> <commit> <base>
                                 Do a hosted run on a GitHub repository: clone it
                                 at <commit>, reconcile against <base>, check, and
                                 deliver the result as a pull request
  mack serve                     Run the hosted service that GitHub calls when a
                                 repository changes; it runs until stopped
`

// Service is what the CLI needs from the factory.
type Service interface {
	Graph(ctx context.Context) (*domain.Graph, error)
	Reconcile(ctx context.Context, base string) (reconcile.Outcome, error)
}

// Runner does a whole hosted run on a GitHub repository and says what it did.
type Runner interface {
	Run(ctx context.Context, repo, commit, base string) (string, error)
}

// Server runs the hosted service until the context ends.
type Server interface {
	Serve(ctx context.Context) error
}

// Run executes one command and returns the process exit code: 0 when all is
// well, 1 when a rule is unmet or the command failed, 2 for wrong usage.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer, svc Service, runner Runner, server Server) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "validate":
		if len(args) > 1 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		graph, err := svc.Graph(ctx)
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintf(stdout, "%d rules, no problems\n", len(graph.Rules()))
		return 0

	case "graph":
		mermaid := len(args) == 2 && args[1] == "--mermaid"
		if len(args) > 2 || (len(args) == 2 && !mermaid) {
			fmt.Fprint(stderr, usage)
			return 2
		}
		graph, err := svc.Graph(ctx)
		if err != nil {
			return fail(stderr, err)
		}
		if mermaid {
			fmt.Fprintln(stdout, "flowchart TD")
			for _, rule := range graph.Rules() {
				fmt.Fprintf(stdout, "  %s[\"%s\"]\n", nodeID(rule.ID), rule.ID)
			}
			for _, rule := range graph.Rules() {
				for _, dep := range rule.DependsOn {
					fmt.Fprintf(stdout, "  %s --> %s\n", nodeID(dep), nodeID(rule.ID))
				}
			}
			return 0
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
		flags.SetOutput(io.Discard)
		base := flags.String("base", "", "git revision to compare the rules against")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		outcome, err := svc.Reconcile(ctx, *base)
		report := outcome.Report()
		if err != nil {
			fmt.Fprint(stdout, report)
			return fail(stderr, err)
		}
		if len(outcome.Results) == 0 {
			// Nothing was reconciled, so there is no review to follow.
			report = "no rules changed\n"
		}
		fmt.Fprint(stdout, report)
		if !outcome.OK() {
			return 1
		}
		return 0

	case "run":
		if runner == nil || len(args) != 4 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		result, err := runner.Run(ctx, args[1], args[2], args[3])
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintln(stdout, result)
		return 0

	case "serve":
		if server == nil || len(args) != 1 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		if err := server.Serve(ctx); err != nil {
			return fail(stderr, err)
		}
		return 0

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

// nodeID turns a rule ID into an identifier Mermaid accepts.
func nodeID(id string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, id)
}

// Package reconcile is the factory's core: it finds the rules a change
// affects and has agents make the code meet them.
package reconcile

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

//go:embed roles/*.md
var roles embed.FS

// maxBuilds is how many times the builder may try to meet one rule.
const maxBuilds = 2

// maxReviewDiff is the largest change, in bytes, that a reviewer is asked to
// judge. A larger one is left for a person.
const maxReviewDiff = 100_000

// RuleRepository reads the rules of the repository being reconciled.
type RuleRepository interface {
	Load(ctx context.Context) ([]domain.Rule, error)
}

// Changes tells which files differ from an earlier revision.
type Changes interface {
	// ChangedFiles returns the paths, relative to the repository root, that
	// were added or modified since base.
	ChangedFiles(ctx context.Context, base string) ([]string, error)
	// Diff returns the uncommitted changes outside the rules as a patch,
	// new files included. It is empty when there are none.
	Diff(ctx context.Context) (string, error)
}

// Agent runs one task and returns the agent's final answer.
type Agent interface {
	Run(ctx context.Context, task domain.Task) (string, error)
}

// Status is the outcome of reconciling one rule.
type Status string

const (
	// Met: the code already met the rule.
	Met Status = "met"
	// Built: the code was changed and now meets the rule.
	Built Status = "built"
	// Unmet: the code still does not meet the rule.
	Unmet Status = "unmet"
)

// Result is the outcome for one rule.
type Result struct {
	Rule   string
	Status Status
	// Detail is the auditor's last findings for an unmet rule, or the
	// builder's summary for a built one.
	Detail string
}

// Review is the reviewer's judgement of everything a run changed.
type Review struct {
	Approved bool
	Findings string
}

// Outcome is what one run did.
type Outcome struct {
	Results []Result
	// Review is nil when the run changed nothing or left a rule unmet: then
	// there is nothing to merge.
	Review *Review
}

// OK reports whether the run left every rule met and nothing that a person
// has to look at.
func (o Outcome) OK() bool {
	for _, r := range o.Results {
		if r.Status == Unmet {
			return false
		}
	}
	return o.Review == nil || o.Review.Approved
}

// Report is the outcome as `mack reconcile` prints it: one line per rule,
// the details of built and unmet rules, and the review.
func (o Outcome) Report() string {
	var b strings.Builder
	for _, r := range o.Results {
		fmt.Fprintf(&b, "%-5s  %s\n", r.Status, r.Rule)
		if r.Detail != "" {
			fmt.Fprintf(&b, "\n%s\n\n", r.Detail)
		}
	}
	if review := o.Review; review != nil {
		if review.Approved {
			b.WriteString("review approved\n")
		} else {
			fmt.Fprintf(&b, "review rejected\n\n%s\n", review.Findings)
		}
	}
	return b.String()
}

type Service struct {
	rules   RuleRepository
	changes Changes
	agent   Agent
}

func NewService(rules RuleRepository, changes Changes, agent Agent) *Service {
	return &Service{rules: rules, changes: changes, agent: agent}
}

// Graph loads and validates the rules.
func (s *Service) Graph(ctx context.Context) (*domain.Graph, error) {
	rules, err := s.rules.Load(ctx)
	if err != nil {
		return nil, err
	}
	return domain.NewGraph(rules)
}

// Reconcile makes the code meet the rules that changed since base and the
// rules that depend on them. With an empty base it covers every rule. When
// every rule ends up met and code was changed, a reviewer judges the change.
func (s *Service) Reconcile(ctx context.Context, base string) (Outcome, error) {
	var outcome Outcome
	loaded, err := s.rules.Load(ctx)
	if err != nil {
		return outcome, err
	}
	graph, err := domain.NewGraph(loaded)
	if err != nil {
		return outcome, err
	}

	targets := graph.Rules()
	if base != "" {
		files, err := s.changes.ChangedFiles(ctx, base)
		if err != nil {
			return outcome, err
		}
		var changed []string
		for _, f := range files {
			if id, ok := domain.RuleIDFromPath(f); ok {
				changed = append(changed, id)
			}
		}
		targets = graph.Affected(changed)
	}

	var built []domain.Rule
	for _, rule := range targets {
		result, err := s.reconcileRule(ctx, graph, rule, loaded)
		if err != nil {
			return outcome, fmt.Errorf("rule %s: %w", rule.ID, err)
		}
		slog.Info("rule reconciled", "rule", rule.ID, "status", result.Status)
		outcome.Results = append(outcome.Results, result)
		if result.Status == Built {
			built = append(built, rule)
		}
	}
	if len(built) == 0 || !outcome.OK() {
		return outcome, nil
	}

	slog.Info("reviewing")
	review, err := s.review(ctx, built)
	if err != nil {
		return outcome, fmt.Errorf("review: %w", err)
	}
	slog.Info("reviewed", "approved", review.Approved)
	outcome.Review = &review
	return outcome, nil
}

// review asks a reviewer, who has seen none of the work, whether the whole
// change may be merged without a person looking at it.
func (s *Service) review(ctx context.Context, built []domain.Rule) (Review, error) {
	diff, err := s.changes.Diff(ctx)
	if err != nil {
		return Review{}, err
	}
	if len(diff) > maxReviewDiff {
		return Review{Findings: fmt.Sprintf("The change is %d bytes, too large to review automatically.", len(diff))}, nil
	}
	var prompt strings.Builder
	prompt.WriteString("Builders changed the code to meet these rules:\n")
	for _, rule := range built {
		fmt.Fprintf(&prompt, "\n%s, a %s rule:\n\n%s\n", rule.ID, rule.Type, rule.Body)
	}
	prompt.WriteString("\nThis is everything they changed, as a patch. It is already applied in the current directory.\n\n")
	prompt.WriteString(diff)

	answer, err := s.run(ctx, domain.Reviewer, true, prompt.String())
	if err != nil {
		return Review{}, err
	}
	approved, findings, err := verdict(answer, "APPROVE", "REJECT")
	return Review{Approved: approved, Findings: findings}, err
}

func (s *Service) reconcileRule(ctx context.Context, graph *domain.Graph, rule domain.Rule, loaded []domain.Rule) (Result, error) {
	slog.Info("auditing", "rule", rule.ID)
	met, findings, err := s.audit(ctx, graph, rule)
	if err != nil {
		return Result{}, err
	}
	if met {
		return Result{Rule: rule.ID, Status: Met}, nil
	}

	for attempt := 1; attempt <= maxBuilds; attempt++ {
		slog.Info("building", "rule", rule.ID, "attempt", attempt)
		summary, err := s.run(ctx, domain.Builder, false,
			describe(graph, rule)+"\n\nThe auditor found that the code does not meet this rule:\n\n"+findings)
		if err != nil {
			return Result{}, err
		}
		// Rules are the humans' side of the contract: a builder that edits
		// them has changed the question instead of answering it.
		after, err := s.rules.Load(ctx)
		if err != nil {
			return Result{}, err
		}
		if !reflect.DeepEqual(loaded, after) {
			return Result{}, errors.New("the builder changed the rules in " + domain.RulesDir)
		}

		slog.Info("auditing", "rule", rule.ID)
		met, findings, err = s.audit(ctx, graph, rule)
		if err != nil {
			return Result{}, err
		}
		if met {
			return Result{Rule: rule.ID, Status: Built, Detail: summary}, nil
		}
	}
	return Result{Rule: rule.ID, Status: Unmet, Detail: findings}, nil
}

// audit asks a fresh auditor whether the code meets the rule.
func (s *Service) audit(ctx context.Context, graph *domain.Graph, rule domain.Rule) (bool, string, error) {
	answer, err := s.run(ctx, domain.Auditor, true, describe(graph, rule))
	if err != nil {
		return false, "", err
	}
	return verdict(answer, "MET", "UNMET")
}

// verdict reads the last line of an agent's answer, which must be
// "VERDICT: " followed by yes or no, and returns everything before it.
func verdict(answer, yes, no string) (bool, string, error) {
	lines := strings.Split(strings.TrimSpace(answer), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	rest := strings.TrimSpace(strings.Join(lines[:len(lines)-1], "\n"))
	switch last {
	case "VERDICT: " + yes:
		return true, rest, nil
	case "VERDICT: " + no:
		return false, rest, nil
	}
	return false, "", fmt.Errorf("the agent gave no verdict; its answer ended with %q", last)
}

func (s *Service) run(ctx context.Context, role domain.Role, readOnly bool, prompt string) (string, error) {
	instructions, err := roles.ReadFile("roles/" + string(role) + ".md")
	if err != nil {
		return "", err
	}
	return s.agent.Run(ctx, domain.Task{
		Role:         role,
		Instructions: string(instructions),
		Prompt:       prompt,
		ReadOnly:     readOnly,
	})
}

// describe writes out a rule and the rules it builds on.
func describe(graph *domain.Graph, rule domain.Rule) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The rule is %s, a %s rule:\n\n%s\n", rule.ID, rule.Type, rule.Body)
	for _, id := range rule.DependsOn {
		dep, _ := graph.Rule(id)
		fmt.Fprintf(&b, "\nIt builds on %s:\n\n%s\n", dep.ID, dep.Body)
	}
	return b.String()
}

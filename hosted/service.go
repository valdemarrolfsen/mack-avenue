// Package hosted does a whole run on a GitHub repository: fetch it, reconcile,
// check, and deliver the result as a pull request.
package hosted

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/valdemarrolfsen/mack-avenue/domain"
	"github.com/valdemarrolfsen/mack-avenue/reconcile"
)

// DefaultCheck is the check command when none is configured.
const DefaultCheck = "make check"

var (
	repoPattern   = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	commitPattern = regexp.MustCompile(`^[0-9a-f]{12,64}$`)
)

// GitHub is the part of GitHub the run uses.
type GitHub interface {
	CloneURL(repo string) string
	DefaultBranch(ctx context.Context, repo string) (string, error)
	// OpenPullRequest returns the new pull request's number and URL.
	OpenPullRequest(ctx context.Context, repo string, title, body, head, base string) (int, string, error)
	// SquashMerge squash-merges the pull request.
	SquashMerge(ctx context.Context, repo string, number int) error
	DeleteBranch(ctx context.Context, repo, branch string) error
}

// Git clones, diffs and pushes. Cloning leaves no credential in the clone.
type Git interface {
	// Clone clones url into the empty directory dir and checks out commit.
	Clone(ctx context.Context, url, commit, dir string) error
	// Patch returns what differs in dir from commit, the one that was checked out,
	// as a patch, new files included, and every path it touches, a moved
	// file under both names. Both are empty when nothing changed.
	Patch(ctx context.Context, dir, commit string) (patch string, paths []string, err error)
	// Apply applies the patch in dir.
	Apply(ctx context.Context, dir, patch string) error
	// CommitAndPush commits all changes in dir to a new branch and pushes it
	// to url.
	CommitAndPush(ctx context.Context, dir, url, branch, message string) error
}

// Reconciler reconciles the repository in one directory.
type Reconciler interface {
	Reconcile(ctx context.Context, base string) (reconcile.Outcome, error)
}

// Checker runs the check command in a directory.
type Checker interface {
	Check(ctx context.Context, dir, command string) error
}

type Service struct {
	GitHub GitHub
	Git    Git
	// Reconciler builds a reconciler whose agents work in dir.
	Reconciler func(dir string) Reconciler
	Checker    Checker
	// CheckCommand is the command to check with; empty means DefaultCheck.
	CheckCommand string
	// TempDir is where run directories are made; empty means the system's.
	TempDir string
}

// Run reconciles repo at commit against base, checks, and delivers the
// result. It returns a one-line description of what it did.
func (s *Service) Run(ctx context.Context, repo, commit, base string) (string, error) {
	if !repoPattern.MatchString(repo) {
		return "", fmt.Errorf("%q is not a repository in the form owner/name", repo)
	}
	if !commitPattern.MatchString(commit) || !commitPattern.MatchString(base) {
		return "", errors.New("the commit and the base must be full or abbreviated commit hashes of at least 12 characters")
	}

	work, err := os.MkdirTemp(s.TempDir, "mack-work")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	url := s.GitHub.CloneURL(repo)
	if err := s.Git.Clone(ctx, url, commit, work); err != nil {
		return "", err
	}

	outcome, reconcileErr := s.Reconciler(work).Reconcile(ctx, base)
	reconciled := reconcileErr == nil && outcome.OK()

	command := s.CheckCommand
	if command == "" {
		command = DefaultCheck
	}
	checkErr := s.Checker.Check(ctx, work, command)
	checked := checkErr == nil
	succeeded := reconciled && checked

	patch, paths, err := s.Git.Patch(ctx, work, commit)
	if err != nil {
		return "", err
	}
	if patch == "" {
		if !succeeded {
			return "", failure(reconcileErr, reconciled, checkErr, "nothing changed")
		}
		return "nothing changed", nil
	}
	for _, p := range paths {
		if guarded(p) {
			return "", fmt.Errorf("the change touches %s, which is never delivered", p)
		}
	}

	defaultBranch, err := s.GitHub.DefaultBranch(ctx, repo)
	if err != nil {
		return "", err
	}
	clone, err := os.MkdirTemp(s.TempDir, "mack-push")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(clone)
	if err := s.Git.Clone(ctx, url, commit, clone); err != nil {
		return "", err
	}
	if err := s.Git.Apply(ctx, clone, patch); err != nil {
		return "", err
	}
	branch := "mack/" + commit[:12]
	if err := s.Git.CommitAndPush(ctx, clone, url, branch, "Meet the rules changed in "+commit[:12]); err != nil {
		return "", err
	}

	number, link, err := s.GitHub.OpenPullRequest(ctx, repo, "Meet the rules changed in "+commit[:12],
		body(outcome, reconciled, checked), branch, defaultBranch)
	if err != nil {
		return "", err
	}
	if !succeeded {
		return "", fmt.Errorf("%w; the pull request %s stays open for a person", failure(reconcileErr, reconciled, checkErr, "the change was not accepted"), link)
	}
	if err := s.GitHub.SquashMerge(ctx, repo, number); err != nil {
		return "", fmt.Errorf("merge %s: %w", link, err)
	}
	if err := s.GitHub.DeleteBranch(ctx, repo, branch); err != nil {
		return "", fmt.Errorf("delete branch %s: %w", branch, err)
	}
	return "merged " + link, nil
}

// guarded reports whether path is somewhere a run may never change.
func guarded(path string) bool {
	return strings.HasPrefix(path, domain.RulesDir+"/") || strings.HasPrefix(path, ".github/")
}

func failure(reconcileErr error, reconciled bool, checkErr error, what string) error {
	var reasons []string
	switch {
	case reconcileErr != nil:
		reasons = append(reasons, "reconciling failed: "+reconcileErr.Error())
	case !reconciled:
		reasons = append(reasons, "reconciling did not succeed")
	}
	if checkErr != nil {
		reasons = append(reasons, "the checks failed: "+checkErr.Error())
	}
	if len(reasons) == 0 {
		return errors.New(what)
	}
	return errors.New(strings.Join(reasons, "; "))
}

func body(outcome reconcile.Outcome, reconciled, checked bool) string {
	var b strings.Builder
	b.WriteString("```\n" + outcome.Report() + "```\n\n")
	if reconciled {
		b.WriteString("Reconciling: succeeded\n")
	} else {
		b.WriteString("Reconciling: failed\n")
	}
	if checked {
		b.WriteString("Checks: passed\n")
	} else {
		b.WriteString("Checks: failed\n")
	}
	return b.String()
}

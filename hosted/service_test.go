package hosted

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/reconcile"
)

const commit = "0123456789abcdef"
const base = "fedcba9876543210"

type fakes struct {
	patchText         string
	patchPaths        []string
	outcome           reconcile.Outcome
	reconcileErr      error
	checkErr          error
	dirs              []string
	checked           string
	pushedBranch      string
	prBody, prBase    string
	merged, deleted   bool
	baseSeen          string
	applied           string
	checkDir, workDir string
}

func (f *fakes) CloneURL(repo string) string                           { return "url/" + repo }
func (f *fakes) DefaultBranch(context.Context, string) (string, error) { return "trunk", nil }
func (f *fakes) SquashMerge(context.Context, string, int) error        { f.merged = true; return nil }
func (f *fakes) DeleteBranch(context.Context, string, string) error    { f.deleted = true; return nil }
func (f *fakes) Check(_ context.Context, dir, command string) error {
	f.checked, f.checkDir = command, dir
	return f.checkErr
}
func (f *fakes) Apply(_ context.Context, _, patch string) error { f.applied = patch; return nil }
func (f *fakes) Patch(context.Context, string, string) (string, []string, error) {
	return f.patchText, f.patchPaths, nil
}
func (f *fakes) Reconcile(_ context.Context, b string) (reconcile.Outcome, error) {
	f.baseSeen = b
	return f.outcome, f.reconcileErr
}
func (f *fakes) Clone(_ context.Context, _, _, dir string) error {
	f.dirs = append(f.dirs, dir)
	return os.WriteFile(dir+"/marker", nil, 0o644)
}
func (f *fakes) CommitAndPush(_ context.Context, _, _, branch, _ string) error {
	f.pushedBranch = branch
	return nil
}
func (f *fakes) OpenPullRequest(_ context.Context, _, _, body, _, baseBranch string) (int, string, error) {
	f.prBody, f.prBase = body, baseBranch
	return 7, "https://example/pull/7", nil
}

func (f *fakes) service(command string) *Service {
	return &Service{
		GitHub: f, Git: f, Checker: f, CheckCommand: command, TempDir: os.TempDir(),
		Reconciler: func(dir string) Reconciler { f.workDir = dir; return f },
	}
}

func built() reconcile.Outcome {
	return reconcile.Outcome{
		Results: []reconcile.Result{{Rule: "a/b", Status: reconcile.Built, Detail: "did it"}},
		Review:  &reconcile.Review{Approved: true},
	}
}

func assertCleaned(t *testing.T, f *fakes) {
	t.Helper()
	if len(f.dirs) == 0 {
		t.Fatal("nothing was cloned")
	}
	for _, d := range f.dirs {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("%s was not removed", d)
		}
	}
}

func TestDeliversAndMerges(t *testing.T) {
	f := &fakes{outcome: built(), patchText: "diff", patchPaths: []string{"x.go"}}
	msg, err := f.service("").Run(context.Background(), "o/n", commit, base)
	if err != nil || !strings.HasPrefix(msg, "merged") {
		t.Fatalf("%q %v", msg, err)
	}
	if f.baseSeen != base || f.checked != "make check" || f.checkDir != f.workDir {
		t.Errorf("base %q check %q in %q (work %q)", f.baseSeen, f.checked, f.checkDir, f.workDir)
	}
	if f.pushedBranch != "mack/0123456789ab" || f.prBase != "trunk" || f.applied != "diff" || !f.merged || !f.deleted {
		t.Errorf("%+v", f)
	}
	for _, want := range []string{"built  a/b", "review approved", "Reconciling: succeeded", "Checks: passed"} {
		if !strings.Contains(f.prBody, want) {
			t.Errorf("body lacks %q:\n%s", want, f.prBody)
		}
	}
	if len(f.dirs) != 2 || f.dirs[0] == f.dirs[1] {
		t.Errorf("want two fresh clones: %v", f.dirs)
	}
	assertCleaned(t, f)
}

func TestCustomCheckCommand(t *testing.T) {
	f := &fakes{}
	if _, err := f.service("just test").Run(context.Background(), "o/n", commit, base); err != nil || f.checked != "just test" {
		t.Errorf("%v %q", err, f.checked)
	}
}

func TestFailingChecksLeavePullRequestOpen(t *testing.T) {
	f := &fakes{outcome: built(), patchText: "diff", patchPaths: []string{"x.go"}, checkErr: errors.New("boom")}
	_, err := f.service("").Run(context.Background(), "o/n", commit, base)
	if err == nil || f.merged || f.deleted || f.prBody == "" || !strings.Contains(f.prBody, "Checks: failed") {
		t.Errorf("%v %+v", err, f)
	}
	assertCleaned(t, f)
}

func TestRejectedReviewLeavesPullRequestOpen(t *testing.T) {
	o := built()
	o.Review = &reconcile.Review{Findings: "no"}
	f := &fakes{outcome: o, patchText: "diff", patchPaths: []string{"x.go"}}
	if _, err := f.service("").Run(context.Background(), "o/n", commit, base); err == nil || f.merged {
		t.Errorf("%v merged=%v", err, f.merged)
	}
}

func TestNothingChanged(t *testing.T) {
	f := &fakes{}
	if msg, err := f.service("").Run(context.Background(), "o/n", commit, base); err != nil || f.prBody != "" || f.pushedBranch != "" {
		t.Errorf("%q %v", msg, err)
	}
	assertCleaned(t, f)

	f = &fakes{checkErr: errors.New("boom")}
	if _, err := f.service("").Run(context.Background(), "o/n", commit, base); err == nil {
		t.Error("failing checks with no change must fail")
	}
	f = &fakes{reconcileErr: errors.New("boom")}
	if _, err := f.service("").Run(context.Background(), "o/n", commit, base); err == nil {
		t.Error("failing reconcile with no change must fail")
	}
	f = &fakes{outcome: reconcile.Outcome{Results: []reconcile.Result{{Rule: "a", Status: reconcile.Unmet}}}}
	if _, err := f.service("").Run(context.Background(), "o/n", commit, base); err == nil {
		t.Error("an unmet rule must fail")
	}
}

func TestGuardedPathsAreNeverDelivered(t *testing.T) {
	for _, path := range []string{".mack/business/x.md", ".github/workflows/ci.yml"} {
		f := &fakes{outcome: built(), patchText: "diff", patchPaths: []string{"ok.go", path}}
		_, err := f.service("").Run(context.Background(), "o/n", commit, base)
		if err == nil || f.pushedBranch != "" || f.prBody != "" {
			t.Errorf("%s: %v %+v", path, err, f)
		}
		assertCleaned(t, f)
	}
}

func TestBadArguments(t *testing.T) {
	f := &fakes{}
	for _, a := range [][3]string{{"nope", commit, base}, {"o/n;x", commit, base}, {"o/n", "abc", base}, {"o/n", commit, "--x"}} {
		if _, err := f.service("").Run(context.Background(), a[0], a[1], a[2]); err == nil {
			t.Errorf("%v accepted", a)
		}
	}
	if len(f.dirs) != 0 {
		t.Error("cloned despite bad arguments")
	}
}

package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/domain"
	"github.com/valdemarrolfsen/mack-avenue/reconcile"
)

type fakeService struct {
	outcome reconcile.Outcome
	err     error
	base    string
}

func (f *fakeService) Graph(context.Context) (*domain.Graph, error) {
	if f.err != nil {
		return nil, f.err
	}
	return domain.NewGraph([]domain.Rule{
		{ID: "technology/go"},
		{ID: "business/cli", DependsOn: []string{"technology/go"}},
	})
}

func (f *fakeService) Reconcile(_ context.Context, base string) (reconcile.Outcome, error) {
	f.base = base
	return f.outcome, f.err
}

func run(svc Service, args ...string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := Run(context.Background(), args, &stdout, &stderr, svc, fakeRunner{}, fakeServer{})
	return code, stdout.String(), stderr.String()
}

func TestValidateAndGraph(t *testing.T) {
	if code, out, _ := run(&fakeService{}, "validate"); code != 0 || out != "2 rules, no problems\n" {
		t.Errorf("validate: %d %q", code, out)
	}
	if code, out, _ := run(&fakeService{}, "graph"); code != 0 || out != "technology/go\nbusiness/cli <- technology/go\n" {
		t.Errorf("graph: %d %q", code, out)
	}
	want := "flowchart TD\n  technology_go[\"technology/go\"]\n  business_cli[\"business/cli\"]\n  technology_go --> business_cli\n"
	if code, out, _ := run(&fakeService{}, "graph", "--mermaid"); code != 0 || out != want {
		t.Errorf("mermaid: %d %q", code, out)
	}
	if code, _, errOut := run(&fakeService{}, "graph", "--bogus"); code != 2 || errOut != usage {
		t.Errorf("bad graph flag: %d %q", code, errOut)
	}
	if code, _, _ := run(&fakeService{}, "validate", "x"); code != 2 {
		t.Errorf("validate extra arg: %d", code)
	}
	if code, _, errOut := run(&fakeService{err: errors.New("a cycle")}, "validate"); code != 1 || errOut != "mack: a cycle\n" {
		t.Errorf("invalid: %d %q", code, errOut)
	}
}

func TestReconcile(t *testing.T) {
	svc := &fakeService{outcome: reconcile.Outcome{
		Results: []reconcile.Result{
			{Rule: "technology/go", Status: reconcile.Met},
			{Rule: "business/cli", Status: reconcile.Built, Detail: "added it"},
		},
		Review: &reconcile.Review{Approved: true},
	}}
	code, out, _ := run(svc, "reconcile", "--base", "abc")
	if code != 0 || svc.base != "abc" || out != "met    technology/go\nbuilt  business/cli\n\nadded it\n\nreview approved\n" {
		t.Errorf("%d base=%q %q", code, svc.base, out)
	}

	svc.outcome.Review = &reconcile.Review{Findings: "it prints the token"}
	if code, out, _ := run(svc, "reconcile"); code != 1 || !strings.HasSuffix(out, "review rejected\n\nit prints the token\n") {
		t.Errorf("rejected: %d %q", code, out)
	}

	svc = &fakeService{outcome: reconcile.Outcome{Results: []reconcile.Result{{Rule: "design/x", Status: reconcile.Unmet, Detail: "still wrong"}}}}
	if code, out, _ := run(svc, "reconcile"); code != 1 || out != "unmet  design/x\n\nstill wrong\n\n" {
		t.Errorf("unmet: %d %q", code, out)
	}

	if code, out, _ := run(&fakeService{}, "reconcile"); code != 0 || out != "no rules changed\n" {
		t.Errorf("nothing: %d %q", code, out)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"deploy"}, {"reconcile", "extra"}, {"reconcile", "--nope"}} {
		if code, _, errOut := run(&fakeService{}, args...); code != 2 || !strings.Contains(errOut, "Usage:") {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		if code, out, _ := run(&fakeService{}, arg); code != 0 || out != usage {
			t.Errorf("%s: %d %q", arg, code, out)
		}
	}
}

func TestServiceErrors(t *testing.T) {
	svc := &fakeService{err: errors.New("broken")}
	if code, _, errOut := run(svc, "graph"); code != 1 || errOut != "mack: broken\n" {
		t.Errorf("graph: %d %q", code, errOut)
	}
	svc = &fakeService{err: errors.New("broken"), outcome: reconcile.Outcome{Results: []reconcile.Result{{Rule: "a", Status: reconcile.Met}}}}
	code, out, errOut := run(svc, "reconcile")
	if code != 1 || errOut != "mack: broken\n" || out != "met    a\n" {
		t.Errorf("reconcile: %d %q %q", code, out, errOut)
	}
}

type fakeRunner struct{}

func (fakeRunner) Run(_ context.Context, repo, commit, base string) (string, error) {
	if repo == "bad/repo" {
		return "", errors.New("no such repository")
	}
	return "ran " + repo + " " + commit + " " + base, nil
}

func TestRun(t *testing.T) {
	if code, out, _ := run(&fakeService{}, "run", "a/b", "c1", "c0"); code != 0 || out != "ran a/b c1 c0\n" {
		t.Errorf("run: %d %q", code, out)
	}
	if code, _, errOut := run(&fakeService{}, "run", "bad/repo", "c1", "c0"); code != 1 || errOut != "mack: no such repository\n" {
		t.Errorf("failing run: %d %q", code, errOut)
	}
	if code, _, errOut := run(&fakeService{}, "run", "a/b"); code != 2 || errOut != usage {
		t.Errorf("run usage: %d %q", code, errOut)
	}
}

type fakeServer struct{}

func (fakeServer) Serve(context.Context) error { return nil }

func TestServe(t *testing.T) {
	if code, _, _ := run(&fakeService{}, "serve"); code != 0 {
		t.Errorf("serve exited %d", code)
	}
	if code, _, _ := run(&fakeService{}, "serve", "x"); code != 2 {
		t.Errorf("serve x exited %d", code)
	}
}

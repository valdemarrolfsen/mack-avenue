package reconcile

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

var errBoom = errors.New("boom")

type failRules struct {
	rules []domain.Rule
	// failFrom makes every Load from that call on (1-based) fail; 0 never.
	failFrom int
	loads    int
}

func (f *failRules) Load(context.Context) ([]domain.Rule, error) {
	f.loads++
	if f.failFrom > 0 && f.loads >= f.failFrom {
		return nil, errBoom
	}
	return f.rules, nil
}

type failChanges struct{ diffErr, filesErr bool }

func (f failChanges) ChangedFiles(context.Context, string) ([]string, error) {
	if f.filesErr {
		return nil, errBoom
	}
	return []string{".mack/design/output.md"}, nil
}

func (f failChanges) Diff(context.Context) (string, error) {
	if f.diffErr {
		return "", errBoom
	}
	return "patch", nil
}

// scriptAgent fails the runs of the given role, otherwise acts like fakeAgent.
type scriptAgent struct {
	fakeAgent
	failRole domain.Role
}

func (s *scriptAgent) Run(ctx context.Context, task domain.Task) (string, error) {
	if task.Role == s.failRole {
		return "", errBoom
	}
	return s.fakeAgent.Run(ctx, task)
}

func newAgent(role domain.Role) *scriptAgent {
	return &scriptAgent{
		fakeAgent: fakeAgent{verdicts: map[string][]string{"design/output": {"UNMET", "MET"}}},
		failRole:  role,
	}
}

func TestGraph(t *testing.T) {
	g, err := NewService(&fakeRules{rules: rules}, nil, nil).Graph(context.Background())
	if err != nil || len(g.Rules()) != len(rules) {
		t.Fatalf("got %v, %v", g, err)
	}
	if _, err := NewService(&failRules{failFrom: 1}, nil, nil).Graph(context.Background()); !errors.Is(err, errBoom) {
		t.Errorf("load error: %v", err)
	}
	cyclic := []domain.Rule{
		{ID: "technology/a", Type: domain.Technology, DependsOn: []string{"technology/b"}},
		{ID: "technology/b", Type: domain.Technology, DependsOn: []string{"technology/a"}},
	}
	if _, err := NewService(&fakeRules{rules: cyclic}, nil, nil).Graph(context.Background()); err == nil {
		t.Error("expected an error for a cycle")
	}
}

func TestReconcileErrors(t *testing.T) {
	missing := []domain.Rule{{ID: "business/x", Type: domain.Business, DependsOn: []string{"technology/none"}}}
	cases := []struct {
		name    string
		rules   RuleRepository
		changes Changes
		agent   Agent
		want    string
		isBoom  bool
	}{
		{"load fails", &failRules{failFrom: 1}, failChanges{}, newAgent(""), "", true},
		{"invalid graph", &fakeRules{rules: missing}, failChanges{}, newAgent(""), "", false},
		{"changed files fail", &failRules{rules: rules}, failChanges{filesErr: true}, newAgent(""), "", true},
		{"audit fails", &failRules{rules: rules}, failChanges{}, newAgent(domain.Auditor), "rule design/output: ", true},
		{"build fails", &failRules{rules: rules}, failChanges{}, newAgent(domain.Builder), "rule design/output: ", true},
		{"tamper check load fails", &failRules{rules: rules, failFrom: 2}, failChanges{}, newAgent(""), "rule design/output: ", true},
		{"diff fails", &failRules{rules: rules}, failChanges{diffErr: true}, newAgent(""), "review: ", true},
		{"review fails", &failRules{rules: rules}, failChanges{}, newAgent(domain.Reviewer), "review: ", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewService(c.rules, c.changes, c.agent).Reconcile(context.Background(), "main")
			if err == nil {
				t.Fatal("expected an error")
			}
			if c.isBoom && !errors.Is(err, errBoom) {
				t.Errorf("got %v", err)
			}
			if !strings.HasPrefix(err.Error(), c.want) {
				t.Errorf("got %q, want prefix %q", err, c.want)
			}
		})
	}
}

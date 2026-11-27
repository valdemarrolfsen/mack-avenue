package reconcile

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

type fakeRules struct {
	rules []domain.Rule
	loads int
	// tamperAfter makes every Load after that many return different rules.
	tamperAfter int
}

func (f *fakeRules) Load(context.Context) ([]domain.Rule, error) {
	f.loads++
	if f.tamperAfter > 0 && f.loads > f.tamperAfter {
		return nil, nil
	}
	return f.rules, nil
}

type fakeChanges []string

func (f fakeChanges) ChangedFiles(context.Context, string) ([]string, error) { return f, nil }

// fakeAgent answers audits from a queue per rule and records every task.
type fakeAgent struct {
	verdicts map[string][]string
	tasks    []domain.Task
}

func (f *fakeAgent) Run(_ context.Context, task domain.Task) (string, error) {
	f.tasks = append(f.tasks, task)
	if task.Role == domain.Builder {
		return "changed things", nil
	}
	for id, queue := range f.verdicts {
		if strings.HasPrefix(task.Prompt, "The rule is "+id+",") {
			f.verdicts[id] = queue[1:]
			return "findings\nVERDICT: " + queue[0], nil
		}
	}
	return "no idea", nil
}

var rules = []domain.Rule{
	{ID: "technology/go", Type: domain.Technology, Body: "Written in Go."},
	{ID: "business/cli", Type: domain.Business, Body: "Has a CLI.", DependsOn: []string{"technology/go"}},
	{ID: "design/output", Type: domain.Design, Body: "Plain output."},
}

func TestReconcileCoversChangedRulesAndDependents(t *testing.T) {
	agent := &fakeAgent{verdicts: map[string][]string{
		"technology/go": {"MET"},
		"business/cli":  {"UNMET", "MET"},
	}}
	svc := NewService(&fakeRules{rules: rules}, fakeChanges{".mack/technology/go.md", "README.md"}, agent)

	got, err := svc.Reconcile(context.Background(), "main")
	if err != nil {
		t.Fatal(err)
	}
	want := []Result{
		{Rule: "technology/go", Status: Met},
		{Rule: "business/cli", Status: Built, Detail: "changed things"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	for _, task := range agent.tasks {
		if task.ReadOnly != (task.Role == domain.Auditor) {
			t.Errorf("%s ran with ReadOnly=%v", task.Role, task.ReadOnly)
		}
		if task.Instructions == "" {
			t.Errorf("%s ran without instructions", task.Role)
		}
	}
	build := agent.tasks[2]
	if build.Role != domain.Builder || !strings.Contains(build.Prompt, "Written in Go.") || !strings.Contains(build.Prompt, "findings") {
		t.Errorf("the builder was not given the rule, what it builds on and the findings: %+v", build)
	}
}

func TestReconcileWithoutBaseCoversEveryRule(t *testing.T) {
	agent := &fakeAgent{verdicts: map[string][]string{
		"technology/go": {"MET"}, "business/cli": {"MET"}, "design/output": {"MET"},
	}}
	got, err := NewService(&fakeRules{rules: rules}, nil, agent).Reconcile(context.Background(), "")
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestReconcileGivesUpAfterMaxBuilds(t *testing.T) {
	agent := &fakeAgent{verdicts: map[string][]string{"design/output": {"UNMET", "UNMET", "UNMET"}}}
	svc := NewService(&fakeRules{rules: rules}, fakeChanges{".mack/design/output.md"}, agent)

	got, err := svc.Reconcile(context.Background(), "main")
	if err != nil {
		t.Fatal(err)
	}
	want := []Result{{Rule: "design/output", Status: Unmet, Detail: "findings"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if len(agent.tasks) != 1+2*maxBuilds {
		t.Fatalf("ran %d tasks", len(agent.tasks))
	}
}

func TestReconcileFailsWhenBuilderChangesRules(t *testing.T) {
	agent := &fakeAgent{verdicts: map[string][]string{"design/output": {"UNMET", "MET"}}}
	svc := NewService(&fakeRules{rules: rules, tamperAfter: 1}, fakeChanges{".mack/design/output.md"}, agent)

	_, err := svc.Reconcile(context.Background(), "main")
	if err == nil || !strings.Contains(err.Error(), "changed the rules") {
		t.Fatalf("got %v", err)
	}
}

func TestReconcileFailsWithoutVerdict(t *testing.T) {
	svc := NewService(&fakeRules{rules: rules}, fakeChanges{".mack/design/output.md"}, &fakeAgent{})
	_, err := svc.Reconcile(context.Background(), "main")
	if err == nil || !strings.Contains(err.Error(), "no verdict") {
		t.Fatalf("got %v", err)
	}
}

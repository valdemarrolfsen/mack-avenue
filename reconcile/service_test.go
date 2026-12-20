package reconcile

import (
	"cmp"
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

// diff is what the fake Changes reports the builders changed.
var diff = "+++ b/cli.go\n+a line"

func (f fakeChanges) Diff(context.Context) (string, error) { return diff, nil }

// fakeAgent answers audits from a queue per rule and records every task.
type fakeAgent struct {
	verdicts map[string][]string
	// review is the reviewer's verdict; empty means APPROVE.
	review string
	tasks  []domain.Task
}

func (f *fakeAgent) Run(_ context.Context, task domain.Task) (string, error) {
	f.tasks = append(f.tasks, task)
	switch task.Role {
	case domain.Builder:
		return "changed things", nil
	case domain.Reviewer:
		return "review findings\nVERDICT: " + cmp.Or(f.review, "APPROVE"), nil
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
	want := Outcome{
		Results: []Result{
			{Rule: "technology/go", Status: Met},
			{Rule: "business/cli", Status: Built, Detail: "changed things"},
		},
		Review: &Review{Approved: true, Findings: "review findings"},
	}
	if !reflect.DeepEqual(got, want) || !got.OK() {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	for _, task := range agent.tasks {
		if task.ReadOnly != (task.Role != domain.Builder) {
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
	review := agent.tasks[len(agent.tasks)-1]
	if review.Role != domain.Reviewer || !strings.Contains(review.Prompt, "Has a CLI.") || strings.Contains(review.Prompt, "Written in Go.") || !strings.Contains(review.Prompt, diff) {
		t.Errorf("the reviewer was not given the built rules, and only those, and the diff: %+v", review)
	}
}

func TestReconcileReportsRejectedAndOversizedChanges(t *testing.T) {
	newService := func(review string) *Service {
		agent := &fakeAgent{review: review, verdicts: map[string][]string{"design/output": {"UNMET", "MET"}}}
		return NewService(&fakeRules{rules: rules}, fakeChanges{".mack/design/output.md"}, agent)
	}

	got, err := newService("REJECT").Reconcile(context.Background(), "main")
	if err != nil {
		t.Fatal(err)
	}
	if got.OK() || !reflect.DeepEqual(got.Review, &Review{Findings: "review findings"}) {
		t.Fatalf("rejected: %+v", got.Review)
	}

	defer func(old string) { diff = old }(diff)
	diff = strings.Repeat("x", maxReviewDiff+1)
	got, err = newService("APPROVE").Reconcile(context.Background(), "main")
	if err != nil {
		t.Fatal(err)
	}
	if got.OK() || !strings.Contains(got.Review.Findings, "too large") {
		t.Fatalf("oversized: %+v", got.Review)
	}
}

func TestReconcileWithoutBaseCoversEveryRule(t *testing.T) {
	agent := &fakeAgent{verdicts: map[string][]string{
		"technology/go": {"MET"}, "business/cli": {"MET"}, "design/output": {"MET"},
	}}
	got, err := NewService(&fakeRules{rules: rules}, nil, agent).Reconcile(context.Background(), "")
	if err != nil || len(got.Results) != 3 || got.Review != nil || !got.OK() {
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
	want := Outcome{Results: []Result{{Rule: "design/output", Status: Unmet, Detail: "findings"}}}
	if !reflect.DeepEqual(got, want) || got.OK() {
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

func TestReport(t *testing.T) {
	o := Outcome{
		Results: []Result{{Rule: "a", Status: Met}, {Rule: "b", Status: Built, Detail: "did it"}},
		Review:  &Review{Approved: false, Findings: "no"},
	}
	want := "met    a\nbuilt  b\n\ndid it\n\nreview rejected\n\nno\n"
	if got := o.Report(); got != want {
		t.Errorf("got %q", got)
	}
}

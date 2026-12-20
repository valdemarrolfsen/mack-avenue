package domain

import (
	"reflect"
	"strings"
	"testing"
)

func ids(rules []Rule) []string {
	var out []string
	for _, r := range rules {
		out = append(out, r.ID)
	}
	return out
}

func TestGraphOrdersDependenciesFirst(t *testing.T) {
	g, err := NewGraph([]Rule{
		{ID: "business/b", DependsOn: []string{"technology/z"}},
		{ID: "technology/z"},
		{ID: "design/a", DependsOn: []string{"business/b"}},
		{ID: "technology/a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"technology/a", "technology/z", "business/b", "design/a"}
	if got := ids(g.Rules()); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGraphRejectsBrokenGraphs(t *testing.T) {
	cases := map[string][]Rule{
		"does not exist": {{ID: "business/a", DependsOn: []string{"business/missing"}}},
		"cycle":          {{ID: "business/a", DependsOn: []string{"business/b"}}, {ID: "business/b", DependsOn: []string{"business/a"}}},
		"defined twice":  {{ID: "business/a"}, {ID: "business/a"}},
	}
	for want, rules := range cases {
		if _, err := NewGraph(rules); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v", want, err)
		}
	}
}

func TestAffectedIncludesDependents(t *testing.T) {
	g, err := NewGraph([]Rule{
		{ID: "technology/go"},
		{ID: "technology/arch", DependsOn: []string{"technology/go"}},
		{ID: "business/cli", DependsOn: []string{"technology/arch"}},
		{ID: "design/output"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := ids(g.Affected([]string{"technology/arch", "business/gone"}))
	want := []string{"technology/arch", "business/cli"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRuleIDFromPath(t *testing.T) {
	cases := map[string]string{
		".mack/business/reconcile.md":      "business/reconcile",
		".mack/go.md":                      "go",
		".mack/payments/refunds/limits.md": "payments/refunds/limits",
		".mack/README.md":                  "",
		".mack/payments/README.md":         "",
		".mack/design/logo.png":            "",
		".mack/design/.md":                 "",
		"domain/rule.go":                   "",
		"docs/.mack/x.md":                  "",
	}
	for path, want := range cases {
		if got, _ := RuleIDFromPath(path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}

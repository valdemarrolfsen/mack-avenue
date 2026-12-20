package fs

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".mack/README.md", "not a rule")
	write(t, root, ".mack/payments/README.md", "not a rule either")
	write(t, root, ".mack/payments/flow.png", "not Markdown")
	write(t, root, ".mack/go.md", "---\ntype: technology\n---\n# Go\n\nWritten in Go.\n")
	write(t, root, ".mack/payments/refunds/limits.md", "---\ntype: business\ndepends_on:\n  - go\n---\n\n# Limits\n")

	got, err := NewRuleRepository(root).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Rule{
		{ID: "go", Type: domain.Technology, Body: "# Go\n\nWritten in Go."},
		{ID: "payments/refunds/limits", Type: domain.Business, DependsOn: []string{"go"}, Body: "# Limits"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLoadRejects(t *testing.T) {
	cases := map[string]string{
		"starts with front matter": "# No front matter",
		"not closed":               "---\ntype: design\n",
		"front matter":             "---\ntype: design\nrequires: [a]\n---\nbody",
		`type is ""`:               "---\ndepends_on: []\n---\nbody",
		`type is "security"`:       "---\ntype: security\n---\nbody",
		"the rule is empty":        "---\ntype: design\n---\n\n",
	}
	for want, content := range cases {
		root := t.TempDir()
		write(t, root, ".mack/any/where/x.md", content)
		if _, err := NewRuleRepository(root).Load(context.Background()); err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), ".mack/any/where/x.md") {
			t.Errorf("%s: got error %v", want, err)
		}
	}
}

func TestLoadWithoutRulesDir(t *testing.T) {
	if _, err := NewRuleRepository(t.TempDir()).Load(context.Background()); err == nil {
		t.Fatal("expected an error when .mack is missing")
	}
}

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
	write(t, root, ".mack/technology/go.md", "# Go\n\nWritten in Go.\n")
	write(t, root, ".mack/business/cli.md", "---\ndepends_on:\n  - technology/go\n---\n\n# CLI\n")

	got, err := NewRuleRepository(root).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Rule{
		{ID: "business/cli", Type: domain.Business, DependsOn: []string{"technology/go"}, Body: "# CLI"},
		{ID: "technology/go", Type: domain.Technology, Body: "# Go\n\nWritten in Go."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLoadRejects(t *testing.T) {
	cases := map[string][2]string{
		"not a rule type":   {".mack/security/x.md", "body"},
		"a rule is a .md":   {".mack/design/x.txt", "body"},
		"not closed":        {".mack/design/x.md", "---\ndepends_on: []\n"},
		"front matter":      {".mack/design/x.md", "---\nrequires: [a]\n---\nbody"},
		"the rule is empty": {".mack/design/x.md", "---\ndepends_on: []\n---\n\n"},
	}
	for want, file := range cases {
		root := t.TempDir()
		write(t, root, file[0], file[1])
		if _, err := NewRuleRepository(root).Load(context.Background()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v", want, err)
		}
	}
}

package pi

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

func TestArgs(t *testing.T) {
	a := &Agent{Model: "anthropic/some-model"}
	audit := strings.Join(a.args(domain.Task{Instructions: "be strict", Prompt: "- judge", ReadOnly: true}), " ")
	for _, want := range []string{"--print", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-context-files", "--no-mcp", "--no-approve", "--append-system-prompt be strict", "--model anthropic/some-model", "--tools read,grep,find,ls", "-- - judge"} {
		if !strings.Contains(audit, want) {
			t.Errorf("auditor args lack %q: %s", want, audit)
		}
	}
	build := strings.Join((&Agent{}).args(domain.Task{Prompt: "build"}), " ")
	if strings.Contains(build, "--tools") || strings.Contains(build, "--model") {
		t.Errorf("builder args restrict tools or set a model: %s", build)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "pi")
	script := "#!/bin/sh\npwd\necho working >&2\n[ \"$1\" = --print ] || exit 3\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	out, err := (&Agent{Bin: bin, Dir: dir, Log: &log}).Run(context.Background(), domain.Task{Role: domain.Builder})
	if err != nil {
		t.Fatal(err)
	}
	if resolved, _ := filepath.EvalSymlinks(dir); strings.TrimSpace(out) != resolved {
		t.Errorf("ran in %q, want %q", out, resolved)
	}
	if log.String() != "working\n" {
		t.Errorf("log: %q", log.String())
	}

	if _, err := (&Agent{Bin: filepath.Join(dir, "missing")}).Run(context.Background(), domain.Task{Role: domain.Auditor}); err == nil {
		t.Fatal("expected an error when pi cannot run")
	}
}

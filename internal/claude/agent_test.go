package claude

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

func TestArgs(t *testing.T) {
	a := &Agent{Model: "sonnet"}
	audit := strings.Join(a.args(domain.Task{Instructions: "be strict", ReadOnly: true}), " ")
	for _, want := range []string{"--print", "--no-session-persistence", "--strict-mcp-config", "--disable-slash-commands", "--safe-mode", "--append-system-prompt be strict", "--model sonnet", "--restricted", "--tools Read,Grep,Glob"} {
		if !strings.Contains(audit, want) {
			t.Errorf("auditor args lack %q: %s", want, audit)
		}
	}
	if strings.Contains(audit, "bypassPermissions") {
		t.Errorf("auditor may bypass permissions: %s", audit)
	}
	build := strings.Join((&Agent{}).args(domain.Task{}), " ")
	if strings.Contains(build, "--tools") || strings.Contains(build, "--model") || !strings.Contains(build, "--permission-mode bypassPermissions") {
		t.Errorf("builder args: %s", build)
	}
}

func TestSubscriptionFirst(t *testing.T) {
	both := []string{"PATH=/bin", "ANTHROPIC_API_KEY=key", "CLAUDE_CODE_OAUTH_TOKEN=token"}
	if got, want := subscriptionFirst(both), []string{"PATH=/bin", "CLAUDE_CODE_OAUTH_TOKEN=token"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// GitHub passes a secret that is not set as an empty variable.
	keyOnly := []string{"ANTHROPIC_API_KEY=key", "CLAUDE_CODE_OAUTH_TOKEN="}
	if got := subscriptionFirst(keyOnly); !reflect.DeepEqual(got, keyOnly) {
		t.Errorf("got %v, want %v", got, keyOnly)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "claude")
	script := "#!/bin/sh\npwd\ncat\necho \"key=$ANTHROPIC_API_KEY\"\necho working >&2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	agent := &Agent{Bin: bin, Dir: dir, Log: &log, Env: []string{"ANTHROPIC_API_KEY=key", "CLAUDE_CODE_OAUTH_TOKEN=token"}}
	out, err := agent.Run(context.Background(), domain.Task{Role: domain.Builder, Prompt: "the prompt\n"})
	if err != nil {
		t.Fatal(err)
	}
	resolved, _ := filepath.EvalSymlinks(dir)
	if want := resolved + "\nthe prompt\nkey=\n"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
	if log.String() != "working\n" {
		t.Errorf("log: %q", log.String())
	}

	if _, err := (&Agent{Bin: filepath.Join(dir, "missing")}).Run(context.Background(), domain.Task{Role: domain.Auditor}); err == nil {
		t.Fatal("expected an error when claude cannot run")
	}
}

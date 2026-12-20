package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRemoteRoundTrip(t *testing.T) {
	ctx := context.Background()
	origin := t.TempDir()
	sh(t, origin, "init", "-q", "-b", "main")
	write(t, filepath.Join(origin, "a.txt"), "one\n")
	write(t, filepath.Join(origin, ".mack/r.md"), "rule\n")
	sh(t, origin, "add", ".")
	sh(t, origin, "commit", "-q", "-m", "first")
	commit := sh(t, origin, "rev-parse", "HEAD")
	// A later commit must not be part of the clone's work tree.
	write(t, filepath.Join(origin, "later.txt"), "x")
	sh(t, origin, "add", ".")
	sh(t, origin, "commit", "-q", "-m", "second")
	sh(t, origin, "config", "receive.denyCurrentBranch", "ignore")

	r := &Remote{Token: "s3cret"}
	work := t.TempDir()
	if err := r.Clone(ctx, origin, commit, work); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(work, "later.txt")); err == nil {
		t.Error("clone is not at the commit")
	}
	config, _ := os.ReadFile(filepath.Join(work, ".git/config"))
	if strings.Contains(string(config), "s3cret") || strings.Contains(string(config), "origin") || sh(t, work, "remote") != "" {
		t.Errorf("clone keeps a remote or credential:\n%s", config)
	}

	if p, paths, err := r.Patch(ctx, work, commit); err != nil || p != "" || paths != nil {
		t.Errorf("clean tree: %q %v %v", p, paths, err)
	}

	write(t, filepath.Join(work, "a.txt"), "two\n")
	write(t, filepath.Join(work, "new/b.txt"), "new\n")
	sh(t, work, "mv", ".mack/r.md", "moved.md")
	patch, paths, err := r.Patch(ctx, work, commit)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"a.txt", "new/b.txt", ".mack/r.md", "moved.md"} {
		if !slices.Contains(paths, want) {
			t.Errorf("paths %v lack %s", paths, want)
		}
	}
	if !strings.Contains(patch, "new/b.txt") {
		t.Errorf("patch lacks the new file:\n%s", patch)
	}

	// Committing in the work directory must not hide the change.
	sh(t, work, "add", "-A")
	sh(t, work, "-c", "user.name=a", "-c", "user.email=a@b", "commit", "-q", "-m", "agent")
	if again, paths2, err := r.Patch(ctx, work, commit); err != nil || again != patch || len(paths2) != len(paths) {
		t.Errorf("patch after the agent committed differs: %v", err)
	}

	fresh := t.TempDir()
	if err := r.Clone(ctx, origin, commit, fresh); err != nil {
		t.Fatal(err)
	}
	if err := r.Apply(ctx, fresh, patch); err != nil {
		t.Fatal(err)
	}
	if err := r.CommitAndPush(ctx, fresh, origin, "mack/x", "msg"); err != nil {
		t.Fatal(err)
	}
	if got := sh(t, origin, "show", "mack/x:new/b.txt"); got != "new" {
		t.Errorf("pushed %q", got)
	}
}

func TestRedact(t *testing.T) {
	r := &Remote{Token: "tok"}
	if got := r.redact("a tok b"); got != "a *** b" {
		t.Error(got)
	}
}

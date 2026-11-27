package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestChangedFiles(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	run("init", "-q")
	write("kept", "1")
	write("committed", "1")
	write("uncommitted", "1")
	write("removed", "1")
	run("add", ".")
	run("commit", "-q", "-m", "base")
	run("tag", "base")

	write("committed", "2")
	run("rm", "-q", "removed")
	run("commit", "-q", "-am", "next")
	write("uncommitted", "2")

	got, err := NewChanges(dir).ChangedFiles(context.Background(), "base")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"committed", "uncommitted"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	if _, err := NewChanges(dir).ChangedFiles(context.Background(), "no-such-ref"); err == nil {
		t.Fatal("expected an error for an unknown base")
	}
}

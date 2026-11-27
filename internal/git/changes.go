// Package git reads what changed in a repository from git.
package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Changes reports changed files in the git repository at Dir.
type Changes struct {
	Dir string
}

func NewChanges(dir string) *Changes {
	return &Changes{Dir: dir}
}

// ChangedFiles returns the files added or modified between base and the
// working tree, so it sees both committed and uncommitted changes.
func (c *Changes) ChangedFiles(ctx context.Context, base string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "diff", "--name-only", "-z", "--diff-filter=AMR", base, "--")
	cmd.Dir = c.Dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w: %s", base, err, strings.TrimSpace(stderr.String()))
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
}

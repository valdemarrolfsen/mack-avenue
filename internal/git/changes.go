// Package git reads what changed in a repository from git.
package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/valdemarrolfsen/mack-avenue/domain"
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
	cmd.Env = scrubbedEnv()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w: %s", base, err, strings.TrimSpace(stderr.String()))
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
}

// Diff returns the uncommitted changes outside the rules as a patch against
// HEAD, new files included. It stages them in a throwaway index, so the
// repository's own index is left as it was.
func (c *Changes) Diff(ctx context.Context) (string, error) {
	tmp, err := os.MkdirTemp("", "mack-index")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	env := append(scrubbedEnv(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"))

	for _, args := range [][]string{
		{"read-tree", "HEAD"},
		{"add", "--all"},
		{"diff", "--cached", "HEAD", "--", ".", ":(exclude)" + domain.RulesDir},
	} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = c.Dir
		cmd.Env = env
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
		}
		if args[0] == "diff" {
			return string(out), nil
		}
	}
	return "", nil
}

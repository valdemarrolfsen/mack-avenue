package git

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Remote clones, diffs and pushes repositories over HTTPS with a token. The
// token reaches git only through its environment for the one command that
// needs it; it is never written to a clone's configuration or remote URL.
type Remote struct {
	Token string
}

// Clone clones url into dir, checks out commit and removes the remote, so
// the clone is left with no way to reach the server and no credential.
func (r *Remote) Clone(ctx context.Context, url, commit, dir string) error {
	if err := r.git(ctx, "", true, "clone", "--no-checkout", url, dir); err != nil {
		return err
	}
	if err := r.git(ctx, dir, false, "checkout", "--detach", commit, "--"); err != nil {
		return err
	}
	return r.git(ctx, dir, false, "remote", "remove", "origin")
}

// Patch returns everything that differs in dir from commit, the commit that
// was checked out, as a patch, new files included and renames shown as a delete and an add, with the paths it
// touches. It stages in a throwaway index, so dir's own index is untouched.
func (r *Remote) Patch(ctx context.Context, dir, commit string) (patch string, paths []string, err error) {
	// An agent may have committed or moved HEAD, so the change is measured
	// against the commit itself.
	base := commit + "^{commit}"
	tmp, err := os.MkdirTemp("", "mack-index")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(tmp)
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(tmp, "index")}
	for _, args := range [][]string{{"read-tree", base}, {"add", "--all"}} {
		if _, err := r.output(ctx, dir, env, false, args...); err != nil {
			return "", nil, err
		}
	}
	names, err := r.output(ctx, dir, env, false, "diff", "--cached", "--no-renames", "--name-only", "-z", base, "--")
	if err != nil {
		return "", nil, err
	}
	paths = strings.FieldsFunc(names, func(c rune) bool { return c == 0 })
	if len(paths) == 0 {
		return "", nil, nil
	}
	patch, err = r.output(ctx, dir, env, false, "diff", "--cached", "--no-renames", "--binary", base, "--")
	return patch, paths, err
}

// Apply applies the patch in dir.
func (r *Remote) Apply(ctx context.Context, dir, patch string) error {
	cmd := r.command(ctx, dir, nil, false, "apply", "--binary", "-")
	cmd.Stdin = strings.NewReader(patch)
	return r.run(cmd, "apply")
}

// CommitAndPush commits everything in dir on a new branch and pushes it to
// url, where url is the address dir was cloned from.
func (r *Remote) CommitAndPush(ctx context.Context, dir, url, branch, message string) error {
	for _, args := range [][]string{
		{"checkout", "-b", branch},
		{"add", "--all"},
		{"-c", "user.name=mack", "-c", "user.email=mack@users.noreply.github.com", "commit", "--no-verify", "-m", message},
	} {
		if err := r.git(ctx, dir, false, args...); err != nil {
			return err
		}
	}
	return r.git(ctx, dir, true, "push", url, "refs/heads/"+branch+":refs/heads/"+branch)
}

func (r *Remote) git(ctx context.Context, dir string, auth bool, args ...string) error {
	_, err := r.output(ctx, dir, nil, auth, args...)
	return err
}

func (r *Remote) output(ctx context.Context, dir string, env []string, auth bool, args ...string) (string, error) {
	cmd := r.command(ctx, dir, env, auth, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := r.run(cmd, args[0]); err != nil {
		return "", err
	}
	return out.String(), nil
}

func (r *Remote) command(ctx context.Context, dir string, env []string, auth bool, args ...string) *exec.Cmd {
	// No hooks, no prompts, and nothing from the machine's git configuration
	// that could decide where the credentials go.
	args = append([]string{"-c", "core.hooksPath=/dev/null"}, args...)
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(scrubbedEnv(), "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, env...)
	if auth {
		header := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:"+r.Token))
		cmd.Env = append(cmd.Env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http.extraHeader", "GIT_CONFIG_VALUE_0="+header)
	}
	return cmd
}

func (r *Remote) run(cmd *exec.Cmd, name string) error {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git %s: %w: %s", name, err, r.redact(strings.TrimSpace(stderr.String())))
	}
	return nil
}

// redact keeps the token out of anything that may be printed.
func (r *Remote) redact(s string) string {
	if r.Token == "" {
		return s
	}
	s = strings.ReplaceAll(s, base64.StdEncoding.EncodeToString([]byte("x-access-token:"+r.Token)), "***")
	return strings.ReplaceAll(s, r.Token, "***")
}

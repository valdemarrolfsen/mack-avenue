// Package pi runs agent tasks with the Pi coding agent
// (https://github.com/earendil-works/pi), one process per task.
package pi

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

// readOnlyTools is what an agent that may not change anything can use.
const readOnlyTools = "read,grep,find,ls"

// Agent runs tasks in the repository at Dir.
type Agent struct {
	// Bin is the pi executable.
	Bin string
	// Model is a Pi model pattern such as "anthropic/claude-sonnet-4-5".
	// Empty means Pi's default.
	Model string
	Dir   string
	// Env is the environment Pi runs in. Nil means this process's own.
	Env []string
	// Log receives what Pi writes to stderr while it works.
	Log io.Writer
}

func (a *Agent) Run(ctx context.Context, task domain.Task) (string, error) {
	cmd := exec.CommandContext(ctx, a.Bin, a.args(task)...)
	cmd.Dir = a.Dir
	cmd.Env = a.Env
	cmd.Stderr = a.Log
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pi %s: %w", task.Role, err)
	}
	return out.String(), nil
}

// args gives every run a clean context: no saved session and nothing loaded
// from the machine or the repository except the role's instructions. The
// rules are the only source of what the code should be.
func (a *Agent) args(task domain.Task) []string {
	args := []string{
		"--print", "--no-session",
		"--no-extensions", "--no-skills", "--no-prompt-templates", "--no-context-files", "--no-mcp",
		"--no-approve",
		"--append-system-prompt", task.Instructions,
	}
	if a.Model != "" {
		args = append(args, "--model", a.Model)
	}
	if task.ReadOnly {
		args = append(args, "--tools", readOnlyTools)
	}
	return append(args, "--", task.Prompt)
}

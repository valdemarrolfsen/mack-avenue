// Package claude runs agent tasks with Claude Code, one process per task. It
// is the runtime for people who bring their own Claude subscription: Claude
// Code signs in with the token `claude setup-token` prints, given to it as
// CLAUDE_CODE_OAUTH_TOKEN.
package claude

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

// readOnlyTools is what an agent that may not change anything can use.
const readOnlyTools = "Read,Grep,Glob"

// Agent runs tasks in the repository at Dir.
type Agent struct {
	// Bin is the claude executable.
	Bin string
	// Model is a Claude Code model name or alias such as "sonnet". Empty
	// means Claude Code's default.
	Model string
	Dir   string
	// Env is the environment Claude Code runs in.
	Env []string
	// Log receives what Claude Code writes to stderr while it works.
	Log io.Writer
}

func (a *Agent) Run(ctx context.Context, task domain.Task) (string, error) {
	cmd := exec.CommandContext(ctx, a.Bin, a.args(task)...)
	cmd.Dir = a.Dir
	cmd.Env = subscriptionFirst(a.Env)
	// The prompt goes in on stdin: --tools takes any number of values, so a
	// prompt on the command line could be read as one of them.
	cmd.Stdin = strings.NewReader(task.Prompt)
	cmd.Stderr = a.Log
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("claude %s: %w", task.Role, err)
	}
	return out.String(), nil
}

// args gives every run a clean context: no saved session, and no skills,
// commands, plugins, hooks or MCP servers from the machine or the repository.
// Safe mode switches all of those customizations off in one go.
func (a *Agent) args(task domain.Task) []string {
	args := []string{
		"--print", "--no-session-persistence",
		"--strict-mcp-config", "--disable-slash-commands",
		"--safe-mode",
		"--append-system-prompt", task.Instructions,
	}
	if a.Model != "" {
		args = append(args, "--model", a.Model)
	}
	if task.ReadOnly {
		// Restricted mode also ignores settings files, so nothing in the
		// repository can hand the auditor a tool that changes things.
		return append(args, "--restricted", "--tools", readOnlyTools)
	}
	// Nobody is there to answer a permission prompt.
	return append(args, "--permission-mode", "bypassPermissions")
}

// subscriptionFirst drops ANTHROPIC_API_KEY when a subscription token is set.
// Claude Code would otherwise prefer the key and bill the run to it.
func subscriptionFirst(env []string) []string {
	subscribed := false
	for _, kv := range env {
		if value, ok := strings.CutPrefix(kv, "CLAUDE_CODE_OAUTH_TOKEN="); ok && value != "" {
			subscribed = true
		}
	}
	if !subscribed {
		return env
	}
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "ANTHROPIC_API_KEY=") {
			out = append(out, kv)
		}
	}
	return out
}

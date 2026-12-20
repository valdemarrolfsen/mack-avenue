// Package shell runs the check command of a hosted run.
package shell

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
)

// Checker runs commands with the environment Env, nothing else.
type Checker struct {
	Env []string
	// Log receives the command's output.
	Log io.Writer
}

// Check runs command with sh in dir.
func (c *Checker) Check(ctx context.Context, dir, command string) error {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = c.Env
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if c.Log != nil {
		c.Log.Write(out.Bytes())
	}
	if err != nil {
		return fmt.Errorf("%q: %w", command, err)
	}
	return nil
}

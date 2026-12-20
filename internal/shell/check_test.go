package shell

import (
	"context"
	"strings"
	"testing"
)

func TestCheckUsesGivenEnvOnly(t *testing.T) {
	var log strings.Builder
	c := &Checker{Env: []string{"KEPT=yes"}, Log: &log}
	if err := c.Check(context.Background(), t.TempDir(), `test "$KEPT" = yes && test -z "$MACK_GITHUB_TOKEN" && echo ok`); err != nil {
		t.Fatal(err)
	}
	if log.String() != "ok\n" {
		t.Errorf("log %q", log.String())
	}
	if err := c.Check(context.Background(), t.TempDir(), "exit 3"); err == nil {
		t.Error("failing command passed")
	}
}

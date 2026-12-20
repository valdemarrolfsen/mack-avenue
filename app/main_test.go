package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestWithoutSecrets(t *testing.T) {
	got := withoutSecrets([]string{"A=1", "MACK_GITHUB_TOKEN=x", "MACK_WEBHOOK_SECRET=y", "MACK_GITHUB_TOKEN_X=keep", "B=2"})
	if want := []string{"A=1", "MACK_GITHUB_TOKEN_X=keep", "B=2"}; !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestNewReconcilerAgents(t *testing.T) {
	for _, agent := range []string{"", "pi", "claude"} {
		t.Setenv("MACK_AGENT", agent)
		t.Setenv("MACK_PI_BIN", "")
		t.Setenv("MACK_CLAUDE_BIN", "")
		svc, err := newReconciler(t.TempDir(), nil)
		if err != nil || svc == nil {
			t.Errorf("agent %q: %v, %v", agent, svc, err)
		}
	}
	t.Setenv("MACK_PI_BIN", "/x/pi")
	t.Setenv("MACK_CLAUDE_BIN", "/x/claude")
	t.Setenv("MACK_AGENT", "claude")
	if _, err := newReconciler(t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}

func TestNewReconcilerRejectsUnknownAgent(t *testing.T) {
	t.Setenv("MACK_AGENT", "gpt")
	svc, err := newReconciler(t.TempDir(), nil)
	if err == nil || svc != nil || !strings.Contains(err.Error(), "gpt") {
		t.Errorf("got %v, %v", svc, err)
	}
}

func TestFailingReportsItsError(t *testing.T) {
	want := errors.New("cannot build")
	if _, err := (failing{want}).Reconcile(context.Background(), "x"); err != want {
		t.Errorf("got %v", err)
	}
}

func TestGuardedRefusesWithoutToken(t *testing.T) {
	g := &guarded{}
	if _, err := g.Run(context.Background(), "o/n", "c", "b"); err == nil || !strings.Contains(err.Error(), "MACK_GITHUB_TOKEN") {
		t.Errorf("got %v", err)
	}
}

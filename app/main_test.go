package main

import (
	"slices"
	"testing"
)

func TestWithoutSecrets(t *testing.T) {
	got := withoutSecrets([]string{"A=1", "MACK_GITHUB_TOKEN=x", "MACK_WEBHOOK_SECRET=y", "MACK_GITHUB_TOKEN_X=keep", "B=2"})
	if want := []string{"A=1", "MACK_GITHUB_TOKEN_X=keep", "B=2"}; !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

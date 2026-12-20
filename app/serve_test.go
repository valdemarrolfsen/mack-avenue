package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

func TestServeRefusesWithoutSettings(t *testing.T) {
	s := &server{getenv: func(string) string { return "" }, log: io.Discard}
	err := s.Serve(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, n := range []string{"MACK_WEBHOOK_SECRET", "MACK_GITHUB_TOKEN", "MACK_REPOSITORIES"} {
		if !strings.Contains(err.Error(), n) {
			t.Errorf("error does not name %s: %v", n, err)
		}
	}
}

func TestServeHealthAndStop(t *testing.T) {
	env := map[string]string{"MACK_WEBHOOK_SECRET": "s", "MACK_GITHUB_TOKEN": "t", "MACK_REPOSITORIES": "o/n", "PORT": "0"}
	addr := make(chan net.Addr, 1)
	s := &server{
		getenv: func(k string) string { return env[k] },
		log:    io.Discard,
		ready:  func(a net.Addr) { addr <- a },
	}
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- s.Serve(ctx) }()
	a := <-addr
	resp, err := http.Get("http://" + a.String() + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("status %d", resp.StatusCode)
	}
	cancel()
	if err := <-errc; err != nil {
		t.Errorf("serve: %v", err)
	}
}

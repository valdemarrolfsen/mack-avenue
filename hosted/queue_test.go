package hosted

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestQueueSerialisesPerRepository(t *testing.T) {
	var mu sync.Mutex
	var order []string
	active := map[string]int{}
	release := make(chan struct{})
	started := make(chan string, 10)
	log := syncBuffer{outcomes: make(chan struct{}, 10)}
	q := &Queue{Log: &log, Run: func(_ context.Context, repo, commit, _ string) (string, error) {
		mu.Lock()
		active[repo]++
		if active[repo] > 1 {
			t.Errorf("two runs at once for %s", repo)
		}
		order = append(order, repo+"@"+commit)
		mu.Unlock()
		started <- repo + "@" + commit
		<-release
		mu.Lock()
		active[repo]--
		mu.Unlock()
		if commit == "c2" {
			return "", errors.New("boom")
		}
		return "done", nil
	}}
	q.Enqueue(context.Background(), Job{"a/x", "c1", "b"})
	q.Enqueue(context.Background(), Job{"a/x", "c2", "b"})
	q.Enqueue(context.Background(), Job{"a/y", "c3", "b"})

	got := map[string]bool{<-started: true, <-started: true}
	if !got["a/x@c1"] || !got["a/y@c3"] {
		t.Fatalf("different repositories should run together: %v", got)
	}
	release <- struct{}{}
	release <- struct{}{}
	if s := <-started; s != "a/x@c2" {
		t.Fatalf("got %s", s)
	}
	release <- struct{}{}

	for i := 0; i < 3; i++ {
		<-log.outcomes
	}
	out := log.String()
	for _, want := range []string{"a/x c1: run started", "a/y c3: run succeeded: done", "a/x c2: run failed: boom"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q:\n%s", want, out)
		}
	}
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
	// outcomes receives one value per logged run outcome.
	outcomes chan struct{}
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, err := s.b.Write(p)
	if s.outcomes != nil && (bytes.Contains(p, []byte("run succeeded")) || bytes.Contains(p, []byte("run failed"))) {
		s.outcomes <- struct{}{}
	}
	return n, err
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

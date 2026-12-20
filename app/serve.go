package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/valdemarrolfsen/mack-avenue/hosted"
	"github.com/valdemarrolfsen/mack-avenue/internal/github"
)

// server is the hosted service: it receives GitHub's webhooks and starts runs.
type server struct {
	getenv func(string) string
	run    func(ctx context.Context, repo, commit, base string) (string, error)
	log    io.Writer
	// ready, when set, is given the address the service listens on.
	ready func(net.Addr)
}

func (s *server) Serve(ctx context.Context) error {
	var missing []string
	for _, name := range []string{"MACK_WEBHOOK_SECRET", "MACK_GITHUB_TOKEN", "MACK_REPOSITORIES"} {
		if s.getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("cannot serve; not set: %s", strings.Join(missing, ", "))
	}
	var repos []string
	for _, r := range strings.Split(s.getenv("MACK_REPOSITORIES"), ",") {
		if r = strings.TrimSpace(r); r != "" {
			repos = append(repos, r)
		}
	}
	if len(repos) == 0 {
		return errors.New("cannot serve; MACK_REPOSITORIES names no repository")
	}
	port := s.getenv("PORT")
	if port == "" {
		port = "8080"
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	// Runs are not tied to a request, but stop with the service.
	queue := &hosted.Queue{Run: s.run, Log: s.log}
	handler := &github.Webhook{
		Secret:       s.getenv("MACK_WEBHOOK_SECRET"),
		Repositories: repos,
		Start: func(p github.Push) {
			queue.Enqueue(ctx, hosted.Job{Repo: p.Repo, Commit: p.After, Base: p.Before})
		},
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	fmt.Fprintf(s.log, "mack: serving %s on %s\n", strings.Join(repos, ", "), ln.Addr())
	if s.ready != nil {
		s.ready(ln.Addr())
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-done
	return nil
}

package github

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /repos/o/n":
			io.WriteString(w, `{"default_branch":"trunk"}`)
		case "POST /repos/o/n/pulls":
			io.WriteString(w, `{"number":7,"html_url":"https://x/7"}`)
		case "PUT /repos/o/n/pulls/7/merge":
			io.WriteString(w, `{}`)
		case "DELETE /repos/o/n/git/refs/heads/mack/abc":
			w.WriteHeader(204)
		default:
			http.Error(w, "nope", 404)
		}
	}))
	defer srv.Close()
	c := &Client{Token: "tok", APIURL: srv.URL}
	ctx := context.Background()

	if b, err := c.DefaultBranch(ctx, "o/n"); err != nil || b != "trunk" {
		t.Errorf("%q %v", b, err)
	}
	if n, u, err := c.OpenPullRequest(ctx, "o/n", "t", "b", "mack/abc", "trunk"); err != nil || n != 7 || u != "https://x/7" {
		t.Errorf("%d %q %v", n, u, err)
	}
	if err := c.SquashMerge(ctx, "o/n", 7); err != nil {
		t.Error(err)
	}
	if err := c.DeleteBranch(ctx, "o/n", "mack/abc"); err != nil {
		t.Error(err)
	}
	if !strings.Contains(calls[2], `"merge_method":"squash"`) {
		t.Errorf("merge call %q", calls[2])
	}
	err := c.SquashMerge(ctx, "o/other", 1)
	if err == nil || strings.Contains(err.Error(), "tok") {
		t.Errorf("error %v", err)
	}
}

func TestCloneURL(t *testing.T) {
	if got := (&Client{}).CloneURL("o/n"); got != "https://github.com/o/n.git" {
		t.Error(got)
	}
	if got := (&Client{WebURL: "http://h/"}).CloneURL("o/n"); got != "http://h/o/n.git" {
		t.Error(got)
	}
}

package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func sign(secret, body string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

func push(ref string, created bool, files string) string {
	c := "false"
	if created {
		c = "true"
	}
	return `{"ref":"` + ref + `","before":"b1","after":"a1","created":` + c +
		`,"commits":[{"added":[],"modified":[` + files + `]}],` +
		`"repository":{"full_name":"o/n","default_branch":"main"}}`
}

func TestWebhook(t *testing.T) {
	cases := []struct {
		name, event, body, sig string
		want                   int
		started                bool
	}{
		{"accepted", "push", push("refs/heads/main", false, `"x.go",".mack/a.md"`), "", 202, true},
		{"bad signature", "push", push("refs/heads/main", false, `".mack/a.md"`), "sha256=00", 401, false},
		{"no signature", "push", push("refs/heads/main", false, `".mack/a.md"`), "none", 401, false},
		{"other branch", "push", push("refs/heads/dev", false, `".mack/a.md"`), "", 204, false},
		{"created", "push", push("refs/heads/main", true, `".mack/a.md"`), "", 204, false},
		{"no rule file", "push", push("refs/heads/main", false, `"a.go"`), "", 204, false},
		{"other event", "ping", "{}", "", 204, false},
		{"other repo", "push", strings.Replace(push("refs/heads/main", false, `".mack/a.md"`), "o/n", "o/other", 1), "", 204, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []Push
			w := &Webhook{Secret: "s", Repositories: []string{"o/n"}, Start: func(p Push) { got = append(got, p) }}
			req := httptest.NewRequest(http.MethodPost, "/webhooks/github", strings.NewReader(c.body))
			req.Header.Set("X-GitHub-Event", c.event)
			sig := c.sig
			if sig == "" {
				sig = sign("s", c.body)
			} else if sig == "none" {
				sig = ""
			}
			req.Header.Set("X-Hub-Signature-256", sig)
			rec := httptest.NewRecorder()
			w.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Errorf("status %d, want %d", rec.Code, c.want)
			}
			if (len(got) == 1) != c.started {
				t.Errorf("started %v", got)
			}
			if c.started && got[0] != (Push{"o/n", "b1", "a1"}) {
				t.Errorf("push %+v", got[0])
			}
		})
	}
}

func TestHealthz(t *testing.T) {
	w := &Webhook{}
	rec := httptest.NewRecorder()
	w.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != 200 {
		t.Errorf("status %d", rec.Code)
	}
}

func serve(w *Webhook, method, path string, body io.Reader, event string, sig string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("X-GitHub-Event", event)
	req.Header.Set("X-Hub-Signature-256", sig)
	rec := httptest.NewRecorder()
	w.ServeHTTP(rec, req)
	return rec
}

func TestWebhookDeletedPush(t *testing.T) {
	body := strings.Replace(push("refs/heads/main", false, `".mack/a.md"`), `"created":false`, `"created":false,"deleted":true`, 1)
	started := false
	w := &Webhook{Secret: "s", Repositories: []string{"o/n"}, Start: func(Push) { started = true }}
	rec := serve(w, http.MethodPost, "/webhooks/github", strings.NewReader(body), "push", sign("s", body))
	if rec.Code != 204 || started {
		t.Errorf("status %d, started %v", rec.Code, started)
	}
}

func TestWebhookRepositoryNameIgnoresCase(t *testing.T) {
	body := strings.Replace(push("refs/heads/main", false, `".mack/a.md"`), "o/n", "O/N", 1)
	var got []Push
	w := &Webhook{Secret: "s", Repositories: []string{"o/n"}, Start: func(p Push) { got = append(got, p) }}
	rec := serve(w, http.MethodPost, "/webhooks/github", strings.NewReader(body), "push", sign("s", body))
	if rec.Code != 202 || len(got) != 1 || got[0].Repo != "o/n" {
		t.Errorf("status %d, got %v", rec.Code, got)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("broken") }

func TestWebhookUnreadableBody(t *testing.T) {
	w := &Webhook{Secret: "s", Start: func(Push) { t.Error("started") }}
	rec := serve(w, http.MethodPost, "/webhooks/github", failingReader{}, "push", "")
	if rec.Code != 400 {
		t.Errorf("status %d", rec.Code)
	}
}

func TestWebhookOversizedBody(t *testing.T) {
	w := &Webhook{Secret: "s", Start: func(Push) { t.Error("started") }}
	body := strings.NewReader(strings.Repeat("x", maxPayload+1))
	rec := serve(w, http.MethodPost, "/webhooks/github", body, "push", "")
	if rec.Code != 400 {
		t.Errorf("status %d", rec.Code)
	}
}

func TestWebhookRouting(t *testing.T) {
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/nowhere"},
		{http.MethodGet, "/webhooks/github"},
		{http.MethodPost, "/healthz"},
		{http.MethodPost, "/webhooks/other"},
	} {
		w := &Webhook{Secret: "s", Start: func(Push) { t.Error("started") }}
		rec := serve(w, c.method, c.path, strings.NewReader("{}"), "push", sign("s", "{}"))
		if rec.Code != 404 {
			t.Errorf("%s %s: status %d", c.method, c.path, rec.Code)
		}
	}
}

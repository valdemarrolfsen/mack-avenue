package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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

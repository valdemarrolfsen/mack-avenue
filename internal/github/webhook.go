package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// maxPayload bounds the webhook body GitHub may send (its own limit is 25 MB).
const maxPayload = 26 << 20

// Push is a push that asks for a hosted run.
type Push struct {
	Repo   string
	Before string
	After  string
}

// Webhook is the HTTP handler GitHub calls. It serves /healthz and
// /webhooks/github.
type Webhook struct {
	Secret string
	// Repositories are the owner/name repositories served.
	Repositories []string
	// Start is given each push that asks for a run. It must not block.
	Start func(Push)
}

func (w *Webhook) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/healthz" && r.Method == http.MethodGet:
		rw.WriteHeader(http.StatusOK)
	case r.URL.Path == "/webhooks/github" && r.Method == http.MethodPost:
		w.receive(rw, r)
	default:
		http.NotFound(rw, r)
	}
}

func (w *Webhook) receive(rw http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(rw, r.Body, maxPayload))
	if err != nil {
		http.Error(rw, "unreadable body", http.StatusBadRequest)
		return
	}
	if !w.signed(r.Header.Get("X-Hub-Signature-256"), body) {
		http.Error(rw, "bad signature", http.StatusUnauthorized)
		return
	}
	if r.Header.Get("X-GitHub-Event") != "push" {
		rw.WriteHeader(http.StatusNoContent)
		return
	}
	push, ok := w.wanted(body)
	if !ok {
		rw.WriteHeader(http.StatusNoContent)
		return
	}
	w.Start(push)
	rw.WriteHeader(http.StatusAccepted)
}

// signed reports whether header is the HMAC-SHA256 of body under the secret.
func (w *Webhook) signed(header string, body []byte) bool {
	sum, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}
	got, err := hex.DecodeString(sum)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(w.Secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

type pushEvent struct {
	Ref     string `json:"ref"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Created bool   `json:"created"`
	Deleted bool   `json:"deleted"`
	Commits []struct {
		Added    []string `json:"added"`
		Modified []string `json:"modified"`
	} `json:"commits"`
	Repository struct {
		FullName      string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
	} `json:"repository"`
}

// wanted decides whether a push event asks for a run.
func (w *Webhook) wanted(body []byte) (Push, bool) {
	var e pushEvent
	if json.Unmarshal(body, &e) != nil {
		return Push{}, false
	}
	repo := ""
	for _, served := range w.Repositories {
		if strings.EqualFold(served, e.Repository.FullName) {
			repo = served
		}
	}
	if repo == "" || e.Repository.DefaultBranch == "" ||
		e.Ref != "refs/heads/"+e.Repository.DefaultBranch ||
		e.Created || e.Deleted || e.Before == "" || e.After == "" {
		return Push{}, false
	}
	for _, c := range e.Commits {
		for _, f := range append(append([]string{}, c.Added...), c.Modified...) {
			if strings.HasPrefix(f, ".mack/") {
				return Push{Repo: repo, Before: e.Before, After: e.After}, true
			}
		}
	}
	return Push{}, false
}

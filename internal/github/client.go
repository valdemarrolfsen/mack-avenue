// Package github is the adapter for GitHub's REST API. It is the only code
// that knows that API, and it uses only the standard library.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client talks to GitHub with a token.
type Client struct {
	Token string
	// APIURL is GitHub's API; empty means https://api.github.com.
	APIURL string
	// WebURL is where repositories are cloned from; empty means https://github.com.
	WebURL string
	// HTTP is the client to use; nil means http.DefaultClient.
	HTTP *http.Client
}

func (c *Client) CloneURL(repo string) string {
	base := strings.TrimSuffix(c.WebURL, "/")
	if base == "" {
		base = "https://github.com"
	}
	return base + "/" + repo + ".git"
}

// DefaultBranch returns the repository's default branch.
func (c *Client) DefaultBranch(ctx context.Context, repo string) (string, error) {
	var out struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := c.do(ctx, http.MethodGet, "/repos/"+repo, nil, &out); err != nil {
		return "", err
	}
	if out.DefaultBranch == "" {
		return "", fmt.Errorf("github: %s has no default branch", repo)
	}
	return out.DefaultBranch, nil
}

// OpenPullRequest opens a pull request and returns its number and URL.
func (c *Client) OpenPullRequest(ctx context.Context, repo, title, body, head, base string) (int, string, error) {
	in := map[string]string{"title": title, "body": body, "head": head, "base": base}
	var out struct {
		Number  int    `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	if err := c.do(ctx, http.MethodPost, "/repos/"+repo+"/pulls", in, &out); err != nil {
		return 0, "", err
	}
	return out.Number, out.HTMLURL, nil
}

// SquashMerge squash-merges a pull request.
func (c *Client) SquashMerge(ctx context.Context, repo string, number int) error {
	return c.do(ctx, http.MethodPut, fmt.Sprintf("/repos/%s/pulls/%d/merge", repo, number),
		map[string]string{"merge_method": "squash"}, nil)
}

// DeleteBranch deletes a branch.
func (c *Client) DeleteBranch(ctx context.Context, repo, branch string) error {
	return c.do(ctx, http.MethodDelete, "/repos/"+repo+"/git/refs/heads/"+(&url.URL{Path: branch}).EscapedPath(), nil, nil)
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	base := strings.TrimSuffix(c.APIURL, "/")
	if base == "" {
		base = "https://api.github.com"
	}
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, body)
	if err != nil {
		return fmt.Errorf("github: %s %s: %w", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		// The URL never holds the token, but keep the error free of anything else.
		return fmt.Errorf("github: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("github: %s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(data)))
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("github: %s %s: %w", method, path, err)
		}
	}
	return nil
}

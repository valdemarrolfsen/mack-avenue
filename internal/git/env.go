package git

import (
	"os"
	"strings"
)

// scrubbedEnv is the process environment without the factory's secrets. Git
// runs programs that a repository's configuration names, and agents can change
// that configuration, so no git command the factory runs may hold the secrets.
// A command that needs the token is given it explicitly.
func scrubbedEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "MACK_GITHUB_TOKEN=") || strings.HasPrefix(kv, "MACK_WEBHOOK_SECRET=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

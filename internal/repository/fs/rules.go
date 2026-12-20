// Package fs reads rules from a repository's .mack directory.
package fs

import (
	"bytes"
	"context"
	"fmt"
	iofs "io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

// RuleRepository reads the rules under <Root>/.mack: every Markdown file
// there, in whatever directories its authors chose, except README.md files.
type RuleRepository struct {
	Root string
}

func NewRuleRepository(root string) *RuleRepository {
	return &RuleRepository{Root: root}
}

func (r *RuleRepository) Load(context.Context) ([]domain.Rule, error) {
	var rules []domain.Rule
	err := filepath.WalkDir(filepath.Join(r.Root, domain.RulesDir), func(path string, entry iofs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(r.Root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		id, ok := domain.RuleIDFromPath(rel)
		if !ok {
			return nil // a README, or something that is not Markdown
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rule, err := parse(content)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		rule.ID = id
		rules = append(rules, rule)
		return nil
	})
	return rules, err
}

// parse splits a rule file into its YAML front matter and its body.
func parse(content []byte) (domain.Rule, error) {
	var meta struct {
		Type      domain.RuleType `yaml:"type"`
		DependsOn []string        `yaml:"depends_on"`
	}
	rest, ok := strings.CutPrefix(string(content), "---\n")
	if !ok {
		return domain.Rule{}, fmt.Errorf("a rule starts with front matter that gives its type")
	}
	front, body, found := strings.Cut(rest, "\n---\n")
	if !found {
		return domain.Rule{}, fmt.Errorf("front matter is not closed with ---")
	}
	dec := yaml.NewDecoder(bytes.NewReader([]byte(front)))
	dec.KnownFields(true)
	if err := dec.Decode(&meta); err != nil {
		return domain.Rule{}, fmt.Errorf("front matter: %w", err)
	}
	if !meta.Type.Valid() {
		return domain.Rule{}, fmt.Errorf("type is %q; use technology, business or design", meta.Type)
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return domain.Rule{}, fmt.Errorf("the rule is empty")
	}
	return domain.Rule{Type: meta.Type, DependsOn: meta.DependsOn, Body: body}, nil
}

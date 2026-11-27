// Package fs reads rules from a repository's .mack directory.
package fs

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/valdemarrolfsen/mack-avenue/domain"
)

// RuleRepository reads the rules under <Root>/.mack/<type>/<name>.md.
type RuleRepository struct {
	Root string
}

func NewRuleRepository(root string) *RuleRepository {
	return &RuleRepository{Root: root}
}

func (r *RuleRepository) Load(context.Context) ([]domain.Rule, error) {
	dir := filepath.Join(r.Root, domain.RulesDir)
	types, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var rules []domain.Rule
	for _, t := range types {
		if !t.IsDir() {
			continue // files beside the type directories, such as a README
		}
		ruleType := domain.RuleType(t.Name())
		if !ruleType.Valid() {
			return nil, fmt.Errorf("%s/%s: not a rule type; use technology, business or design", domain.RulesDir, t.Name())
		}
		files, err := os.ReadDir(filepath.Join(dir, t.Name()))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			rel := domain.RulesDir + "/" + t.Name() + "/" + f.Name()
			id, ok := domain.RuleIDFromPath(rel)
			if !ok || f.IsDir() {
				return nil, fmt.Errorf("%s: a rule is a .md file directly in its type's directory", rel)
			}
			content, err := os.ReadFile(filepath.Join(r.Root, rel))
			if err != nil {
				return nil, err
			}
			rule, err := parse(content)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", rel, err)
			}
			rule.ID, rule.Type = id, ruleType
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

// parse splits a rule file into its optional YAML front matter and its body.
func parse(content []byte) (domain.Rule, error) {
	var meta struct {
		DependsOn []string `yaml:"depends_on"`
	}
	body := string(content)
	if rest, ok := strings.CutPrefix(body, "---\n"); ok {
		front, after, found := strings.Cut(rest, "\n---\n")
		if !found {
			return domain.Rule{}, fmt.Errorf("front matter is not closed with ---")
		}
		dec := yaml.NewDecoder(bytes.NewReader([]byte(front)))
		dec.KnownFields(true)
		if err := dec.Decode(&meta); err != nil {
			return domain.Rule{}, fmt.Errorf("front matter: %w", err)
		}
		body = after
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return domain.Rule{}, fmt.Errorf("the rule is empty")
	}
	return domain.Rule{DependsOn: meta.DependsOn, Body: body}, nil
}

// Package domain holds the models of the factory: rules, the graph they form
// and the tasks handed to agents. It depends on nothing else in the module.
package domain

import (
	"path"
	"strings"
)

// RulesDir is where a repository keeps its rules, relative to its root.
const RulesDir = ".mack"

// RuleType is the kind of a rule. A rule states its own type.
type RuleType string

const (
	Technology RuleType = "technology"
	Business   RuleType = "business"
	Design     RuleType = "design"
)

// Valid reports whether t is one of the known rule types.
func (t RuleType) Valid() bool {
	return t == Technology || t == Business || t == Design
}

// Rule is one statement a human wrote that the code must satisfy.
type Rule struct {
	// ID is the rule's path under RulesDir without ".md", such as
	// "payments/refunds/limits". How rules are laid out is up to their authors.
	ID   string
	Type RuleType
	// DependsOn lists the IDs of the rules this rule builds on.
	DependsOn []string
	// Body is the rule itself, in Markdown.
	Body string
}

// RuleIDFromPath turns a path relative to the repository root, such as
// ".mack/payments/refunds/limits.md", into the rule ID
// "payments/refunds/limits". Every Markdown file under RulesDir is a rule,
// however deep, except files named README.md. It reports false for any other
// path.
func RuleIDFromPath(rel string) (string, bool) {
	rel = path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	under, ok := strings.CutPrefix(rel, RulesDir+"/")
	if !ok || path.Base(under) == "README.md" {
		return "", false
	}
	id, ok := strings.CutSuffix(under, ".md")
	if !ok || id == "" || strings.HasSuffix(id, "/") {
		return "", false
	}
	return id, true
}

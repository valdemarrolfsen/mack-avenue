// Package domain holds the models of the factory: rules, the graph they form
// and the tasks handed to agents. It depends on nothing else in the module.
package domain

import (
	"path"
	"strings"
)

// RulesDir is where a repository keeps its rules, relative to its root.
const RulesDir = ".mack"

// RuleType is the kind of a rule. It is the directory the rule lives in.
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
	// ID is "<type>/<name>", taken from the rule's path under RulesDir.
	ID   string
	Type RuleType
	// DependsOn lists the IDs of the rules this rule builds on.
	DependsOn []string
	// Body is the rule itself, in Markdown.
	Body string
}

// RuleIDFromPath turns a path relative to the repository root, such as
// ".mack/business/reconcile.md", into the rule ID "business/reconcile".
// It reports false for paths that are not rule files.
func RuleIDFromPath(rel string) (string, bool) {
	rel = path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	parts := strings.Split(rel, "/")
	if len(parts) != 3 || parts[0] != RulesDir || !RuleType(parts[1]).Valid() {
		return "", false
	}
	name, ok := strings.CutSuffix(parts[2], ".md")
	if !ok || name == "" {
		return "", false
	}
	return parts[1] + "/" + name, true
}

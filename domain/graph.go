package domain

import (
	"fmt"
	"sort"
	"strings"
)

// Graph is a validated set of rules: every dependency exists and there are no
// cycles.
type Graph struct {
	// ordered holds the rules with every rule after the rules it depends on.
	ordered    []Rule
	dependents map[string][]string
}

// NewGraph validates the rules and orders them so that dependencies come
// first. Rules with no order between them are sorted by ID.
func NewGraph(rules []Rule) (*Graph, error) {
	byID := make(map[string]Rule, len(rules))
	for _, r := range rules {
		if _, dup := byID[r.ID]; dup {
			return nil, fmt.Errorf("rule %s is defined twice", r.ID)
		}
		byID[r.ID] = r
	}

	g := &Graph{dependents: make(map[string][]string)}
	waiting := make(map[string]int, len(rules))
	var ready []string
	for _, r := range rules {
		for _, dep := range r.DependsOn {
			if _, ok := byID[dep]; !ok {
				return nil, fmt.Errorf("rule %s depends on %s, which does not exist", r.ID, dep)
			}
			g.dependents[dep] = append(g.dependents[dep], r.ID)
		}
		waiting[r.ID] = len(r.DependsOn)
		if len(r.DependsOn) == 0 {
			ready = append(ready, r.ID)
		}
	}

	for len(ready) > 0 {
		sort.Strings(ready)
		id := ready[0]
		ready = ready[1:]
		g.ordered = append(g.ordered, byID[id])
		delete(waiting, id)
		for _, dependent := range g.dependents[id] {
			waiting[dependent]--
			if waiting[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
	}
	if len(waiting) > 0 {
		var cycle []string
		for id := range waiting {
			cycle = append(cycle, id)
		}
		sort.Strings(cycle)
		return nil, fmt.Errorf("rules depend on each other in a cycle: %s", strings.Join(cycle, ", "))
	}
	return g, nil
}

// Rules returns every rule, dependencies first.
func (g *Graph) Rules() []Rule { return g.ordered }

// Rule returns the rule with the given ID.
func (g *Graph) Rule(id string) (Rule, bool) {
	for _, r := range g.ordered {
		if r.ID == id {
			return r, true
		}
	}
	return Rule{}, false
}

// Affected returns the changed rules and every rule that depends on one of
// them, directly or not, dependencies first. Unknown IDs are ignored.
func (g *Graph) Affected(changed []string) []Rule {
	hit := make(map[string]bool)
	queue := append([]string(nil), changed...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if hit[id] {
			continue
		}
		hit[id] = true
		queue = append(queue, g.dependents[id]...)
	}
	var out []Rule
	for _, r := range g.ordered {
		if hit[r.ID] {
			out = append(out, r)
		}
	}
	return out
}

package validator

import (
	"cry-053/internal/domain"
)

func Dependencies(p domain.ConfigPackage) []domain.ValidationIssue {
	issues := []domain.ValidationIssue{}
	seen := map[string]bool{}
	for _, s := range p.Sources {
		if seen[s.Name] {
			issues = append(issues, issue("duplicate_name", "sources."+s.Name, "source names must be unique"))
		}
		seen[s.Name] = true
	}
	graph := map[string][]string{}
	for _, s := range p.Sources {
		graph[s.Name] = append([]string(nil), s.References...)
	}
	for _, s := range p.Sources {
		if cycle(graph, s.Name, map[string]bool{}, map[string]bool{}) {
			issues = append(issues, issue("cycle", "sources."+s.Name, "source dependencies contain a cycle"))
		}
	}
	for name, refs := range graph {
		for _, ref := range refs {
			if !seen[ref] {
				issues = append(issues, issue("missing_reference", "sources."+name, "referenced source does not exist: "+ref))
			}
		}
	}
	return issues
}

func cycle(g map[string][]string, node string, visiting, visited map[string]bool) bool {
	if visiting[node] {
		return true
	}
	if visited[node] {
		return false
	}
	visiting[node] = true
	for _, next := range g[node] {
		if cycle(g, next, visiting, visited) {
			return true
		}
	}
	delete(visiting, node)
	visited[node] = true
	return false
}

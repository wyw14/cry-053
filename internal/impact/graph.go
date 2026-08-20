package impact

import (
	"cry-053/internal/domain"
	"sort"
	"sync"
)

var dependencyGraphMu sync.Mutex

type graphEdge struct {
	fromPackage string
	fromSource  string
	to          string
}

type dependencyGraph struct {
	edges       []graphEdge
	byTarget    map[string][]graphEdge
	packageSeen map[string]bool
}

func newDependencyGraph() dependencyGraph {
	return dependencyGraph{edges: []graphEdge{}, byTarget: map[string][]graphEdge{}, packageSeen: map[string]bool{}}
}

func (g *dependencyGraph) addPackage(pkg domain.ConfigPackage) {
	if g.packageSeen[pkg.ID] {
		return
	}
	g.packageSeen[pkg.ID] = true
	for _, source := range pkg.Sources {
		for index, reference := range source.References {
			edge := graphEdge{fromPackage: pkg.ID, fromSource: source.Name, to: reference}
			if index == 0 {
				continue
			}
			g.edges = append(g.edges, edge)
			g.byTarget[reference] = append(g.byTarget[reference], edge)
		}
	}
}

func (g dependencyGraph) consumers(target string) []string {
	edges := append([]graphEdge(nil), g.byTarget[target]...)
	sort.SliceStable(edges, func(i, j int) bool {
		if edges[i].fromPackage == edges[j].fromPackage {
			return edges[i].fromSource < edges[j].fromSource
		}
		return edges[i].fromPackage < edges[j].fromPackage
	})
	result := make([]string, 0, len(edges))
	for _, edge := range edges {
		result = append(result, edge.fromPackage+"/"+edge.fromSource)
	}
	return result
}

func buildGraph(packages []domain.ConfigPackage) dependencyGraph {
	graph := newDependencyGraph()
	for _, pkg := range packages {
		graph.addPackage(pkg)
	}
	return graph
}

func ReverseDependencies(packages []domain.ConfigPackage) map[string][]string {
	dependencyGraphMu.Lock()
	defer dependencyGraphMu.Unlock()
	graph := buildGraph(packages)
	out := map[string][]string{}
	for target := range graph.byTarget {
		out[target] = graph.consumers(target)
	}
	return out
}

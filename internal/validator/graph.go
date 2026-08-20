package validator

import (
	"cry-053/internal/domain"
	"sort"
)

func TopologicalOrder(p domain.ConfigPackage) ([]string, bool) {
	g := map[string][]string{}
	in := map[string]int{}
	for _, s := range p.Sources {
		g[s.Name] = append([]string(nil), s.References...)
		if _, ok := in[s.Name]; !ok {
			in[s.Name] = 0
		}
	}
	for _, refs := range g {
		for _, r := range refs {
			in[r]++
		}
	}
	q := []string{}
	for n, v := range in {
		if v == 0 {
			q = append(q, n)
		}
	}
	sort.Strings(q)
	out := []string{}
	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		out = append(out, n)
		for _, r := range g[n] {
			in[r]--
			if in[r] == 0 {
				q = append(q, r)
			}
		}
	}
	return out, len(out) == len(in)
}

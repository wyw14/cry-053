package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/impact"
)

func Compare(a, b domain.ConfigPackage) domain.Diff { return impact.DiffPackages(a, b) }
func ChangedPaths(d domain.Diff) []string {
	out := []string{}
	for _, c := range d.Changes {
		out = append(out, c.Path)
	}
	return out
}

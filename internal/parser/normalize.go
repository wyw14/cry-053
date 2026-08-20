package parser

import (
	"cry-053/internal/domain"
	"sort"
	"strings"
)

func Normalize(p domain.ConfigPackage) domain.ConfigPackage {
	p.ID = strings.TrimSpace(p.ID)
	p.Label = strings.TrimSpace(p.Label)
	sort.SliceStable(p.Sources, func(i, j int) bool { return p.Sources[i].Name < p.Sources[j].Name })
	for i := range p.Sources {
		p.Sources[i].Name = strings.TrimSpace(p.Sources[i].Name)
		p.Sources[i].Environment = strings.ToLower(strings.TrimSpace(p.Sources[i].Environment))
		sort.Strings(p.Sources[i].References)
	}
	return p
}

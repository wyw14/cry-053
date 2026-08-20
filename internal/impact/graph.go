package impact

import (
	"cry-053/internal/domain"
)

func ReverseDependencies(packages []domain.ConfigPackage) map[string][]string {
	out := map[string][]string{}
	for _, p := range packages {
		for _, s := range p.Sources {
			for _, ref := range s.References {
				out[ref] = append(out[ref], p.ID+"/"+s.Name)
			}
		}
	}
	return out
}

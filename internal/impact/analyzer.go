package impact

import "cry-053/internal/domain"

func Analyze(p domain.ConfigPackage, all []domain.ConfigPackage) domain.Impact {
	out := domain.Impact{PackageID: p.ID, Consumers: map[string][]string{}}
	names := map[string]bool{}
	for _, s := range p.Sources {
		names[s.Name] = true
		out.Affected = append(out.Affected, s.Name)
	}
	for _, other := range all {
		for _, s := range other.Sources {
			for _, ref := range s.References {
				if names[ref] {
					out.Consumers[ref] = append(out.Consumers[ref], other.ID+"/"+s.Name)
				}
			}
		}
	}
	return out
}

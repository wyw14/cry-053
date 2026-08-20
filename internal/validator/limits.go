package validator

import "cry-053/internal/domain"

func Limits(p domain.ConfigPackage) []domain.ValidationIssue {
	out := []domain.ValidationIssue{}
	if len(p.Sources) > 1000 {
		out = append(out, issue("too_many_sources", "sources", "package exceeds 1000 source limit"))
	}
	for _, s := range p.Sources {
		if len(s.Values) > 100 {
			out = append(out, issue("too_many_fields", s.Name, "source exceeds field limit"))
		}
	}
	return out
}

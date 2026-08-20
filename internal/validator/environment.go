package validator

import "cry-053/internal/domain"

func Environment(p domain.ConfigPackage, allowed map[string]bool) []domain.ValidationIssue {
	issues := []domain.ValidationIssue{}
	for _, s := range p.Sources {
		if !allowed[s.Environment] {
			issues = append(issues, issue("environment_conflict", "sources."+s.Name+".environment", "environment is not allowed: "+s.Environment))
		}
	}
	return issues
}

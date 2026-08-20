package validator

import (
	"cry-053/internal/domain"
	"strings"
)

func Conflicts(p domain.ConfigPackage) []domain.ValidationIssue {
	issues := []domain.ValidationIssue{}
	endpoints := map[string]string{}
	for _, s := range p.Sources {
		if owner, ok := endpoints[s.Endpoint]; ok && strings.TrimSpace(s.Endpoint) != "" && owner != s.Name {
			issues = append(issues, issue("endpoint_conflict", "sources."+s.Name+".endpoint", "endpoint is already assigned to "+owner))
		}
		if s.Endpoint != "" {
			endpoints[s.Endpoint] = s.Name
		}
	}
	return issues
}

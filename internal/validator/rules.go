package validator

import (
	"cry-053/internal/domain"
	"regexp"
)

var nameRule = regexp.MustCompile(`^[a-z][a-z0-9_.-]{1,63}$`)

func Naming(p domain.ConfigPackage) []domain.ValidationIssue {
	out := []domain.ValidationIssue{}
	for _, s := range p.Sources {
		if !nameRule.MatchString(s.Name) {
			out = append(out, issue("invalid_name", "sources."+s.Name, "source name must be lowercase and stable"))
		}
	}
	return out
}
func SensitiveFields(p domain.ConfigPackage, types map[string]domain.ConfigType) []domain.ValidationIssue {
	out := []domain.ValidationIssue{}
	for _, s := range p.Sources {
		t, ok := types[s.Type]
		if !ok {
			continue
		}
		for _, key := range t.Sensitive {
			if value, exists := s.Values[key]; exists && value == "" {
				out = append(out, issue("empty_sensitive", "sources."+s.Name+".values."+key, "sensitive value cannot be empty"))
			}
		}
	}
	return out
}

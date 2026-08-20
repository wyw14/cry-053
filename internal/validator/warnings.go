package validator

import (
	"cry-053/internal/domain"
	"strings"
)

func Warnings(p domain.ConfigPackage) []domain.ValidationIssue {
	out := []domain.ValidationIssue{}
	if strings.Contains(strings.ToLower(p.Label), "test") {
		out = append(out, domain.ValidationIssue{Code: "test_label", Path: "label", Line: 1, Message: "label looks like a test package", Severity: "warning"})
	}
	for _, s := range p.Sources {
		if s.Endpoint == "localhost" {
			out = append(out, domain.ValidationIssue{Code: "local_endpoint", Path: s.Name, Line: 1, Message: "localhost endpoint is environment-specific", Severity: "warning"})
		}
	}
	return out
}

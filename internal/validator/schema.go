package validator

import (
	"cry-053/internal/domain"
	"fmt"
)

func Schema(p domain.ConfigPackage, types map[string]domain.ConfigType) []domain.ValidationIssue {
	issues := make([]domain.ValidationIssue, 0)
	if p.ID == "" {
		issues = append(issues, issue("missing_id", "id", "package id is required", ""))
	}
	if p.Label == "" {
		issues = append(issues, issue("missing_label", "label", "package label is required", ""))
	}
	if len(p.Sources) == 0 {
		issues = append(issues, issue("no_sources", "sources", "at least one data source is required", ""))
	}
	for i, s := range p.Sources {
		path := fmt.Sprintf("sources[%d]", i)
		if s.Name == "" {
			issues = append(issues, issue("missing_name", path+".name", "source name is required", ""))
		}
		if s.Type == "" {
			issues = append(issues, issue("missing_type", path+".type", "source type is required", ""))
		}
		if s.Environment == "" {
			issues = append(issues, issue("missing_environment", path+".environment", "environment is required", ""))
		}
		if t, ok := types[s.Type]; ok {
			for _, key := range t.Required {
				if _, exists := s.Values[key]; !exists {
					issues = append(issues, issue("missing_field", path+".values."+key, "required field is missing", ""))
				}
			}
		}
	}
	return issues
}

func issue(code, path, message string, suggestions ...string) domain.ValidationIssue {
	suggestion := ""
	if len(suggestions) > 0 {
		suggestion = suggestions[0]
	}
	return domain.ValidationIssue{Code: code, Path: path, Line: 1, Message: message, Severity: "error", Suggestion: suggestion}
}

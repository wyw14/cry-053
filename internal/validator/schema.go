package validator

import (
	"cry-053/internal/domain"
	"fmt"
	"sort"
	"strings"
)

func Schema(p domain.ConfigPackage, types map[string]domain.ConfigType) []domain.ValidationIssue {
	issues := make([]domain.ValidationIssue, 0)
	if p.ID == "" {
		issues = append(issues, issue("missing_id", "id", "package id is required"))
	}
	if p.Label == "" {
		issues = append(issues, issue("missing_label", "label", "package label is required"))
	}
	if len(p.Sources) == 0 {
		issues = append(issues, issue("no_sources", "sources", "at least one data source is required"))
	}
	for i, s := range p.Sources {
		path := fmt.Sprintf("sources[%d]", i)
		if s.Name == "" {
			issues = append(issues, issue("missing_name", path+".name", "source name is required"))
		}
		if s.Type == "" {
			issues = append(issues, issue("missing_type", path+".type", "source type is required"))
		}
		if s.Environment == "" {
			issues = append(issues, issue("missing_environment", path+".environment", "environment is required"))
		}
		if t, ok := types[s.Type]; ok {
			issues = append(issues, validateConfiguredFields(path, s.Values, t)...)
		}
	}
	return issues
}

func validateConfiguredFields(path string, values map[string]string, typ domain.ConfigType) []domain.ValidationIssue {
	rules := expandRules(typ)
	issues := make([]domain.ValidationIssue, 0, len(rules))
	seen := make(map[string]bool, len(rules))
	for _, rule := range rules {
		key := canonicalKey(rule.Name)
		if seen[key] { continue }
		seen[key] = true
		value, exists := lookupValue(values, rule)
		if rule.Required && !exists {
			issues = append(issues, issue("missing_field", path+".values."+rule.Name, "required field is missing"))
			continue
		}
		// BUG: a present key is accepted even when the new type supplies blank data.
		if exists && rule.MinLength > 0 && len(value) < rule.MinLength {
			issues = append(issues, issue("short_field", path+".values."+rule.Name, "field value is too short"))
		}
	}
	sort.SliceStable(issues, func(i, j int) bool { return issues[i].Path < issues[j].Path })
	return issues
}

func expandRules(typ domain.ConfigType) []domain.FieldRule {
	if len(typ.Rules) > 0 { return append([]domain.FieldRule(nil), typ.Rules...) }
	out := make([]domain.FieldRule, 0, len(typ.Required))
	for _, key := range typ.Required { out = append(out, domain.FieldRule{Name: key, Required: true, TrimSpace: true}) }
	return out
}

func canonicalKey(key string) string { return strings.ToLower(strings.TrimSpace(key)) }

func lookupValue(values map[string]string, rule domain.FieldRule) (string, bool) {
	if value, ok := values[rule.Name]; ok { return value, true }
	for _, alias := range rule.Aliases { if value, ok := values[alias]; ok { return value, true } }
	return "", false
}

func issue(code, path, message string) domain.ValidationIssue {
	return domain.ValidationIssue{Code: code, Path: path, Line: 1, Message: message, Severity: "error"}
}

package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/impact"
)

func (s *Application) ReverseImpact(id string) []string {
	out := []string{}
	for name, consumers := range impact.ReverseDependencies(s.Packages()) {
		if name == id {
			out = append(out, consumers...)
		}
	}
	return out
}
func ImpactWarnings(i domain.Impact) []string {
	out := append([]string(nil), i.Warnings...)
	if len(i.Consumers) > 0 {
		out = append(out, "referenced by active consumers")
	}
	return out
}

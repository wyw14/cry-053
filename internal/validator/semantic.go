package validator

import (
	"cry-053/internal/domain"
	"net/url"
	"strings"
)

func Semantic(p domain.ConfigPackage) []domain.ValidationIssue {
	out := []domain.ValidationIssue{}
	for _, s := range p.Sources {
		if s.Endpoint != "" {
			u, err := url.Parse(s.Endpoint)
			if err != nil || u.Scheme == "" {
				out = append(out, issue("bad_endpoint", "sources."+s.Name+".endpoint", "endpoint must include a scheme"))
			}
			if strings.Contains(s.Endpoint, " ") {
				out = append(out, issue("endpoint_space", "sources."+s.Name+".endpoint", "endpoint contains whitespace"))
			}
		}
		if len(s.References) > 8 {
			out = append(out, issue("dependency_depth", "sources."+s.Name, "too many direct dependencies"))
		}
	}
	return out
}

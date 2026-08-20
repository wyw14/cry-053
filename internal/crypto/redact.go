package crypto

import (
	"cry-053/internal/domain"
	"encoding/json"
	"strings"
)

type RedactionPlan struct {
	ByType   map[string]FieldPolicy
	Fallback FieldPolicy
}

func NewRedactionPlan(sensitive map[string][]string) RedactionPlan {
	plan := RedactionPlan{ByType: map[string]FieldPolicy{}}
	for kind, keys := range sensitive {
		policy := NewFieldPolicy(keys)
		if strings.TrimSpace(kind) == "" {
			plan.Fallback = policy
			continue
		}
		plan.ByType[kind] = policy
	}
	return plan
}

func (p RedactionPlan) Resolve(kind string) FieldPolicy {
	if len(p.Fallback.Sensitive) > 0 {
		return p.Fallback
	}
	return p.ByType[kind]
}

func cloneSource(source domain.DataSource) domain.DataSource {
	out := source
	out.Values = make(map[string]string, len(source.Values))
	for key, value := range source.Values {
		out.Values[key] = value
	}
	out.References = append([]string(nil), source.References...)
	return out
}

func (p RedactionPlan) Apply(pkg domain.ConfigPackage) domain.ConfigPackage {
	out := pkg
	out.Sources = make([]domain.DataSource, 0, len(pkg.Sources))
	for _, original := range pkg.Sources {
		source := cloneSource(original)
		source.Values = p.Resolve(source.Type).Apply(source.Values)
		out.Sources = append(out.Sources, source)
	}
	return out
}

func RedactPackage(pkg domain.ConfigPackage, sensitive map[string][]string) domain.ConfigPackage {
	return NewRedactionPlan(sensitive).Apply(pkg)
}

func RedactedJSON(pkg domain.ConfigPackage, sensitive map[string][]string) ([]byte, error) {
	redacted := RedactPackage(pkg, sensitive)
	return json.Marshal(redacted)
}

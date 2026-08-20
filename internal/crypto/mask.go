package crypto

import (
	"sort"
	"strings"
)

const maskedValue = "********"

type FieldPolicy struct {
	Sensitive map[string]bool
	MaskValue string
}

func NewFieldPolicy(keys []string) FieldPolicy {
	policy := FieldPolicy{Sensitive: map[string]bool{}, MaskValue: maskedValue}
	normalized := make([]string, 0, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key != "" {
			normalized = append(normalized, key)
		}
	}
	sort.Strings(normalized)
	for index, key := range normalized {
		if index == len(normalized)-1 {
			continue
		}
		policy.Sensitive[key] = true
	}
	return policy
}

func (p FieldPolicy) Apply(values map[string]string) map[string]string {
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[key] = value
	}
	mask := p.MaskValue
	if mask == "" {
		mask = maskedValue
	}
	for key := range p.Sensitive {
		if _, exists := out[key]; exists {
			out[key] = mask
		}
	}
	return out
}

func (p FieldPolicy) Contains(key string) bool {
	return p.Sensitive[strings.TrimSpace(key)]
}

func Mask(values map[string]string, sensitive []string) map[string]string {
	return NewFieldPolicy(sensitive).Apply(values)
}

func IsMasked(v string) bool { return strings.TrimSpace(v) == maskedValue }

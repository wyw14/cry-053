package service

import (
	"cry-053/internal/domain"
	"fmt"
)

func CheckPolicy(p domain.ConfigPackage, policy domain.RetentionPolicy) error {
	if !policy.Valid() {
		return fmt.Errorf("invalid retention policy")
	}
	for _, s := range p.Sources {
		if policy.Protects(s.Environment) && p.State != domain.StatePublished {
			return fmt.Errorf("protected environment %s requires publication", s.Environment)
		}
	}
	return nil
}

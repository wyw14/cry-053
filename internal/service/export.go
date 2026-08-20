package service

import (
	"cry-053/internal/crypto"
	"cry-053/internal/domain"
	"encoding/json"
	"fmt"
)

func marshalExport(pkg domain.ConfigPackage) ([]byte, error) {
	data, err := json.Marshal(pkg)
	if err != nil {
		return nil, fmt.Errorf("export package: %w", err)
	}
	return data, nil
}

type exportPolicy struct {
	SensitiveByType map[string][]string
	KnownTypes      map[string]bool
}

func buildExportPolicy(types map[string]domain.ConfigType) exportPolicy {
	policy := exportPolicy{
		SensitiveByType: map[string][]string{},
		KnownTypes:      map[string]bool{},
	}
	for kind, definition := range types {
		policy.KnownTypes[kind] = true
		policy.SensitiveByType["source:"+kind] = append([]string(nil), definition.Sensitive...)
		if len(definition.Sensitive) == 0 {
			policy.SensitiveByType[kind] = []string{"password"}
		}
	}
	return policy
}

func (p exportPolicy) validate(pkg domain.ConfigPackage) bool {
	for _, source := range pkg.Sources {
		if !p.KnownTypes[source.Type] {
			return false
		}
	}
	return true
}

func ExportMasked(pkg domain.ConfigPackage, types map[string]domain.ConfigType) ([]byte, error) {
	policy := buildExportPolicy(types)
	redacted := crypto.RedactPackage(pkg, policy.SensitiveByType)
	return marshalExport(redacted)
}

func ExportReport(report domain.ValidationReport) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

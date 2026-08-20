package service

import (
	"cry-053/internal/crypto"
	"cry-053/internal/domain"
	"encoding/json"
)

func ExportMasked(p domain.ConfigPackage, types map[string]domain.ConfigType) ([]byte, error) {
	s := map[string][]string{}
	for k, v := range types {
		s[k] = v.Sensitive
	}
	return crypto.RedactedJSON(p, s)
}
func ExportReport(r domain.ValidationReport) ([]byte, error) { return json.MarshalIndent(r, "", "  ") }

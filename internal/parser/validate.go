package parser

import (
	"cry-053/internal/domain"
	"encoding/json"
	"fmt"
)

func DecodeSource(raw json.RawMessage) (domain.DataSource, error) {
	var s domain.DataSource
	if err := json.Unmarshal(raw, &s); err != nil {
		return s, err
	}
	if s.Name == "" {
		return s, fmt.Errorf("source name is required")
	}
	return s, nil
}
func EncodePackage(p domain.ConfigPackage) ([]byte, error) { return json.Marshal(p) }
func Clone(p domain.ConfigPackage) domain.ConfigPackage {
	out := p
	out.Sources = append([]domain.DataSource(nil), p.Sources...)
	for i := range out.Sources {
		out.Sources[i].References = append([]string(nil), p.Sources[i].References...)
		out.Sources[i].Values = map[string]string{}
		for k, v := range p.Sources[i].Values {
			out.Sources[i].Values[k] = v
		}
	}
	return out
}

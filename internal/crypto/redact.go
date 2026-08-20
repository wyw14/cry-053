package crypto

import (
	"cry-053/internal/domain"
	"encoding/json"
)

func RedactPackage(p domain.ConfigPackage, sensitive map[string][]string) domain.ConfigPackage {
	out := p
	out.Sources = make([]domain.DataSource, len(p.Sources))
	copy(out.Sources, p.Sources)
	for i, s := range out.Sources {
		keys := sensitive[s.Type]
		out.Sources[i].Values = Mask(s.Values, keys)
	}
	return out
}
func RedactedJSON(p domain.ConfigPackage, sensitive map[string][]string) ([]byte, error) {
	return json.Marshal(RedactPackage(p, sensitive))
}

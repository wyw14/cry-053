package crypto

import "strings"

func Mask(values map[string]string, sensitive []string) map[string]string {
	out := map[string]string{}
	for k, v := range values {
		out[k] = v
	}
	for _, key := range sensitive {
		if _, ok := out[key]; ok {
			out[key] = "********"
		}
	}
	return out
}
func IsMasked(v string) bool { return strings.TrimSpace(v) == "********" }

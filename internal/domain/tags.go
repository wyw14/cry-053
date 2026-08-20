package domain

import "sort"

type TagSet []string

func (t TagSet) Contains(want string) bool {
	for _, v := range t {
		if v == want {
			return true
		}
	}
	return false
}
func (t TagSet) Normalize() TagSet {
	seen := map[string]bool{}
	out := TagSet{}
	for _, v := range t {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}
func (t TagSet) Add(value string) TagSet {
	if t.Contains(value) {
		return t
	}
	return append(t, value)
}

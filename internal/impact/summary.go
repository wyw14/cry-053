package impact

import (
	"cry-053/internal/domain"
	"sort"
)

type Summary struct {
	Sources      int
	Environments []string
	Referenced   int
	Breaking     bool
}

func Summarize(p domain.ConfigPackage) Summary {
	env := map[string]bool{}
	refs := 0
	for _, s := range p.Sources {
		env[s.Environment] = true
		refs += len(s.References)
	}
	out := Summary{Sources: len(p.Sources), Referenced: refs}
	for e := range env {
		out.Environments = append(out.Environments, e)
	}
	sort.Strings(out.Environments)
	return out
}

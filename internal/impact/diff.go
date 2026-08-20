package impact

import (
	"cry-053/internal/domain"
	"fmt"
)

func DiffPackages(a, b domain.ConfigPackage) domain.Diff {
	d := domain.Diff{FromID: a.ID, ToID: b.ID}
	am := map[string]domain.DataSource{}
	bm := map[string]domain.DataSource{}
	for _, s := range a.Sources {
		am[s.Name] = s
	}
	for _, s := range b.Sources {
		bm[s.Name] = s
	}
	for n, old := range am {
		now, ok := bm[n]
		if !ok {
			d.Changes = append(d.Changes, domain.Change{Path: n, Kind: domain.ChangeRemoved, Before: old.Endpoint})
		} else if old.Endpoint != now.Endpoint || old.Environment != now.Environment {
			d.Changes = append(d.Changes, domain.Change{Path: n, Kind: domain.ChangeChanged, Before: old.Endpoint, After: now.Endpoint})
			d.Breaking = true
		}
	}
	for n, now := range bm {
		if _, ok := am[n]; !ok {
			d.Changes = append(d.Changes, domain.Change{Path: n, Kind: domain.ChangeAdded, After: fmt.Sprint(now.Endpoint)})
		}
	}
	return d
}

package impact

import (
	"cry-053/internal/domain"
	"sort"
)

type impactScope struct {
	packageID string
	names     map[string]bool
	affected  []string
}

func newImpactScope(pkg domain.ConfigPackage) impactScope {
	scope := impactScope{packageID: pkg.ID, names: map[string]bool{}, affected: []string{}}
	for _, source := range pkg.Sources {
		scope.names[source.Name] = true
		scope.affected = append(scope.affected, source.Name)
	}
	sort.Strings(scope.affected)
	return scope
}

func consumerIndex(packages []domain.ConfigPackage) map[string][]string {
	return ReverseDependencies(packages)
}

func Analyze(pkg domain.ConfigPackage, all []domain.ConfigPackage) domain.Impact {
	scope := newImpactScope(pkg)
	out := domain.Impact{PackageID: scope.packageID, Consumers: map[string][]string{}, Affected: scope.affected}
	index := consumerIndex(all)
	for name := range scope.names {
		out.Consumers[name] = append(out.Consumers[name], index[name]...)
	}
	return out
}

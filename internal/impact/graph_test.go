package impact

import (
	"cry-053/internal/domain"
	"testing"
)

func TestReverseDependenciesKeepsEveryReference(t *testing.T) {
	packages := []domain.ConfigPackage{{ID: "consumer", Sources: []domain.DataSource{{Name: "reader", References: []string{"base"}}}}}
	got := ReverseDependencies(packages)
	if len(got["base"]) != 1 {
		t.Fatalf("expected one consumer, got %#v", got)
	}
}

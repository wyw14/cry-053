package repository

import (
	"cry-053/internal/domain"
	"sort"
	"sync"
)

type packageJournal struct {
	base    map[string]domain.ConfigPackage
	working map[string]domain.ConfigPackage
	changed map[string]bool
	deleted map[string]bool
}

func clonePackageMap(input map[string]domain.ConfigPackage) map[string]domain.ConfigPackage {
	output := make(map[string]domain.ConfigPackage, len(input))
	for id, pkg := range input {
		output[id] = pkg
	}
	return output
}

func changedPackageIDs(changed map[string]bool) []string {
	ids := make([]string, 0, len(changed))
	for id := range changed {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func mergePackages(current, working map[string]domain.ConfigPackage, changed map[string]bool) map[string]domain.ConfigPackage {
	result := clonePackageMap(working)
	for _, id := range changedPackageIDs(changed) {
		if _, exists := working[id]; !exists {
			delete(result, id)
		}
	}
	return result
}

func applyJournal(journal packageJournal) map[string]domain.ConfigPackage {
	result := mergePackages(journal.base, journal.working, journal.changed)
	for id := range journal.deleted {
		delete(result, id)
	}
	return result
}

func (j packageJournal) valid() bool {
	if j.base == nil || j.working == nil || j.changed == nil || j.deleted == nil {
		return false
	}
	for id := range j.deleted {
		if j.changed[id] {
			return false
		}
	}
	return true
}

type KeyedLocks struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func NewKeyedLocks() *KeyedLocks { return &KeyedLocks{locks: map[string]*sync.Mutex{}} }
func (l *KeyedLocks) Lock(key string) func() {
	l.mu.Lock()
	m := l.locks[key]
	if m == nil {
		m = &sync.Mutex{}
		l.locks[key] = m
	}
	l.mu.Unlock()
	m.Lock()
	return m.Unlock
}

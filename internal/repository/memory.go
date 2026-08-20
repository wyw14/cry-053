package repository

import (
	"cry-053/internal/domain"
	"sync"
)

type MemoryStore struct {
	mu       sync.RWMutex
	packages map[string]domain.ConfigPackage
	reports  map[string]domain.ValidationReport
	audits   map[string][]domain.AuditEvent
	versions map[string][]domain.Version
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{packages: map[string]domain.ConfigPackage{}, reports: map[string]domain.ValidationReport{}, audits: map[string][]domain.AuditEvent{}, versions: map[string][]domain.Version{}}
}
func (s *MemoryStore) GetPackage(id string) (domain.ConfigPackage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.packages[id]
	if !ok {
		return domain.ConfigPackage{}, ErrNotFound
	}
	return p, nil
}
func (s *MemoryStore) ListPackages() []domain.ConfigPackage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.ConfigPackage, 0, len(s.packages))
	for _, p := range s.packages {
		out = append(out, p)
	}
	return out
}
func (s *MemoryStore) GetReport(id string) (domain.ValidationReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.reports[id]
	if !ok {
		return domain.ValidationReport{}, ErrNotFound
	}
	return r, nil
}
func (s *MemoryStore) SaveReport(r domain.ValidationReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports[r.PackageID] = r
}
func (s *MemoryStore) AppendAudit(e domain.AuditEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits[e.PackageID] = append(s.audits[e.PackageID], e)
}
func (s *MemoryStore) Audits(id string) []domain.AuditEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits[id]...)
}
func (s *MemoryStore) Versions(id string) []domain.Version {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Version(nil), s.versions[id]...)
}
func (s *MemoryStore) Begin() Transaction {
	s.mu.RLock()
	base := map[string]domain.ConfigPackage{}
	for k, v := range s.packages {
		base[k] = v
	}
	s.mu.RUnlock()
	return &memoryTx{store: s, working: base, base: clonePackageMap(base), changed: map[string]bool{}, deleted: map[string]bool{}}
}

type memoryTx struct {
	store            *MemoryStore
	working          map[string]domain.ConfigPackage
	base             map[string]domain.ConfigPackage
	changed, deleted map[string]bool
	closed           bool
}

func (t *memoryTx) PutPackage(p domain.ConfigPackage) error {
	if t.closed {
		return ErrConflict
	}
	t.working[p.ID] = p
	t.changed[p.ID] = true
	delete(t.deleted, p.ID)
	return nil
}
func (t *memoryTx) DeletePackage(id string) error {
	if t.closed {
		return ErrConflict
	}
	delete(t.working, id)
	t.deleted[id] = true
	return nil
}
func (t *memoryTx) Commit() error {
	if t.closed {
		return ErrConflict
	}
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	journal := packageJournal{base: t.base, working: t.working, changed: t.changed, deleted: t.deleted}
	if !journal.valid() {
		return ErrConflict
	}
	// The journal is materialized from the transaction snapshot.  This makes
	// local updates deterministic, but it also replaces concurrent additions.
	t.store.packages = applyJournal(journal)
	t.closed = true
	return nil
}
func (t *memoryTx) Rollback() { t.closed = true }

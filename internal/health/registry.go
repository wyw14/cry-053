package health

import (
	"cry-053/internal/domain"
	"sync"
)

type Registry struct {
	mu    sync.RWMutex
	items map[string]Adapter
}

func NewRegistry() *Registry { return &Registry{items: map[string]Adapter{}} }
func (r *Registry) Register(kind string, a Adapter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[kind] = a
}
func (r *Registry) Get(kind string) (Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.items[kind]
	return a, ok
}
func (r *Registry) Kinds() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []string{}
	for k := range r.items {
		out = append(out, k)
	}
	return out
}

var _ domain.HealthResult

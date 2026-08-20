package health

import (
	"cry-053/internal/domain"
	"sync"
	"time"
)

type Cache struct {
	mu    sync.RWMutex
	ttl   time.Duration
	items map[string]domain.HealthResult
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{ttl: ttl, items: map[string]domain.HealthResult{}}
}
func (c *Cache) Put(r domain.HealthResult) { c.mu.Lock(); defer c.mu.Unlock(); c.items[r.Source] = r }
func (c *Cache) Get(source string) (domain.HealthResult, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	r, ok := c.items[source]
	if !ok || time.Since(r.CheckedAt) > c.ttl {
		return domain.HealthResult{}, false
	}
	return r, true
}

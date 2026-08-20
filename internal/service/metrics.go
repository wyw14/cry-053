package service

import (
	"sync"
	"time"
)

type Metrics struct {
	mu                                     sync.RWMutex
	validated, imported, published, failed int64
	lastValidation                         time.Time
}

func (m *Metrics) Validated() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.validated++
	m.lastValidation = time.Now().UTC()
}
func (m *Metrics) Imported()  { m.mu.Lock(); defer m.mu.Unlock(); m.imported++ }
func (m *Metrics) Published() { m.mu.Lock(); defer m.mu.Unlock(); m.published++ }
func (m *Metrics) Failed()    { m.mu.Lock(); defer m.mu.Unlock(); m.failed++ }

type MetricsSnapshot struct {
	Validated      int64     `json:"validated"`
	Imported       int64     `json:"imported"`
	Published      int64     `json:"published"`
	Failed         int64     `json:"failed"`
	LastValidation time.Time `json:"last_validation"`
}

func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return MetricsSnapshot{Validated: m.validated, Imported: m.imported, Published: m.published, Failed: m.failed, LastValidation: m.lastValidation}
}

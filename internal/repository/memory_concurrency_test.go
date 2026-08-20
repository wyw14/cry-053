package repository

import (
	"cry-053/internal/domain"
	"sync"
	"testing"
)

func TestConcurrentTransactionsPreserveBothPackages(t *testing.T) {
	s := NewMemoryStore()
	start := make(chan struct{})
	ready := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tx := s.Begin()
			ready <- struct{}{}
			<-start
			_ = tx.PutPackage(domain.ConfigPackage{ID: string(rune('a' + i)), Label: "pkg", State: domain.StateDraft})
			if err := tx.Commit(); err != nil {
				t.Errorf("commit: %v", err)
			}
		}(i)
	}
	<-ready
	<-ready
	close(start)
	wg.Wait()
	if got := len(s.ListPackages()); got != 2 {
		t.Fatalf("concurrent commits lost a package: got %d", got)
	}
}

package service

import (
	"bytes"
	"context"
	"cry-053/internal/audit"
	"cry-053/internal/repository"
	"testing"
)

func TestValidateRejectsCycleAndPreservesZeroWrites(t *testing.T) {
	s := repository.NewMemoryStore()
	a := NewApplication(s, audit.NewLogger(&bytes.Buffer{}))
	body := []byte(`{"id":"pkg-1","label":"demo","sources":[{"name":"a","type":"postgres","environment":"development","endpoint":"db-a","references":["b"],"values":{"database":"d","user":"u"}},{"name":"b","type":"postgres","environment":"development","endpoint":"db-b","references":["a"],"values":{"database":"d","user":"u"}}]}`)
	p, r, err := a.Validate(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	if r.Valid {
		t.Fatal("cycle should be invalid")
	}
	if len(s.ListPackages()) != 0 {
		t.Fatal("validation must not write packages")
	}
	if p.ID != "pkg-1" {
		t.Fatal("parsed package missing")
	}
}

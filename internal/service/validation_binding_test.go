package service

import (
	"context"
	"cry-053/internal/audit"
	"cry-053/internal/repository"
	"io"
	"strings"
	"testing"
)

func TestImportRejectsPackageChangedAfterValidation(t *testing.T) {
	app := NewApplication(repository.NewMemoryStore(), audit.NewLogger(io.Discard))
	const document = `{"id":"pkg-bound","label":"bound","sources":[{"name":"db","type":"postgres","environment":"development","endpoint":"db.internal","values":{"database":"main","user":"svc"}}]}`
	p, report, err := app.Validate(context.TODO(), []byte(document))
	if err != nil {
		t.Fatal(err)
	}
	if !report.Valid {
		t.Fatalf("seed package unexpectedly invalid: %#v", report.Issues)
	}
	delete(p.Sources[0].Values, "user")
	if _, _, err := app.Import(context.TODO(), p, "operator"); err == nil {
		t.Fatal("changed package was imported using a stale validation report")
	} else if !strings.Contains(err.Error(), "changed after validation") {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := len(app.Packages()); got != 0 {
		t.Fatalf("failed import persisted %d packages", got)
	}
}

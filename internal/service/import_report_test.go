package service

import (
	"bytes"
	"context"
	"cry-053/internal/audit"
	"cry-053/internal/repository"
	"strings"
	"testing"
)

func TestImportReportProvidesRepairSuggestions(t *testing.T) {
	var log bytes.Buffer
	a := NewApplication(repository.NewMemoryStore(), audit.NewLogger(&log))
	body := []byte(`{"id":"pkg-report","label":"demo","sources":[{"name":"db","type":"postgres","environment":"development","values":{"database":"main"}}]}`)
	_, report, imported, err := a.ValidateDetailed(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	if report.Valid || imported.Accepted {
		t.Fatal("invalid import unexpectedly accepted")
	}
	if len(imported.RepairSummary()) == 0 {
		t.Fatal("missing readable repair suggestions")
	}
	if !strings.Contains(imported.RepairSummary()[0], "user") {
		t.Fatalf("suggestion=%v", imported.RepairSummary())
	}
	logger := audit.NewLogger(&log)
	logger.WriteImportReport(imported, "operator")
	if !strings.Contains(log.String(), "repair_suggestions") {
		t.Fatalf("audit report omitted repair suggestions: %s", log.String())
	}
}

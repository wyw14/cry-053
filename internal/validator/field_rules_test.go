package validator

import (
	"cry-053/internal/domain"
	"strings"
	"testing"
)

func TestSchemaRejectsBlankRequiredFieldForNewType(t *testing.T) {
	typ := domain.ConfigType{Name: "warehouse", Required: []string{"account"}, Rules: []domain.FieldRule{{Name: "account", Required: true, TrimSpace: true}}}
	p := domain.ConfigPackage{ID: "pkg-field", Label: "field", Sources: []domain.DataSource{{Name: "warehouse-a", Type: "warehouse", Environment: "staging", Values: map[string]string{"account": "   "}}}}
	issues := Schema(p, map[string]domain.ConfigType{"warehouse": typ})
	if len(issues) == 0 || issues[0].Code != "blank_field" {
		t.Fatalf("expected blank_field, got %#v", issues)
	}
	if !strings.Contains(issues[0].Path, "account") {
		t.Fatalf("unexpected path: %s", issues[0].Path)
	}
}

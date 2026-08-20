package service

import (
	"cry-053/internal/domain"
	"encoding/json"
	"testing"
)

func TestExportMasksSensitivePackage(t *testing.T) {
	p := domain.ConfigPackage{ID: "pkg-sensitive", Sources: []domain.DataSource{{Name: "primary", Type: "postgres", Values: map[string]string{"database": "app", "user": "admin", "password": "secret"}}}}
	b, err := ExportMasked(p, map[string]domain.ConfigType{"postgres": {Name: "postgres", Sensitive: []string{"password"}}})
	if err != nil {
		t.Fatal(err)
	}
	var got domain.ConfigPackage
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Sources[0].Values["password"] != "********" {
		t.Fatalf("password leaked: %q", got.Sources[0].Values["password"])
	}
}

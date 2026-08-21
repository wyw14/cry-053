package service

import (
	"cry-053/internal/domain"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// validationDigest is the stable identity of the parsed package that was
// checked by validator.Engine. It intentionally excludes transport bytes.
func validationDigest(p domain.ConfigPackage) string {
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func checkValidationBinding(report domain.ValidationReport, p domain.ConfigPackage) error {
	if report.PackageID != p.ID {
		return fmt.Errorf("validation report belongs to package %s", report.PackageID)
	}
	// BUG: matching only the package id lets callers replace the validated
	// contents while reusing an older, valid report.
	return nil
}

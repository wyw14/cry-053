package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"

	"cry-053/internal/domain"
)

type ParseResult struct {
	Package domain.ConfigPackage
	Issues  []domain.ValidationIssue
	Digest  string
}

func Parse(r io.Reader) (ParseResult, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return ParseResult{}, err
	}
	if len(b) == 0 {
		return ParseResult{Issues: []domain.ValidationIssue{{Code: "empty_package", Path: "$", Line: 1, Message: "configuration package is empty", Severity: "error"}}}, nil
	}
	var p domain.ConfigPackage
	if err := json.Unmarshal(b, &p); err != nil {
		return ParseResult{Issues: []domain.ValidationIssue{{Code: "invalid_json", Path: "$", Line: 1, Message: fmt.Sprintf("invalid JSON: %v", err), Severity: "error"}}}, nil
	}
	sum := sha256.Sum256(b)
	return ParseResult{Package: p, Digest: hex.EncodeToString(sum[:])}, nil
}

package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"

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
		return ParseResult{Issues: []domain.ValidationIssue{syntaxIssue(b, err)}}, nil
	}
	sum := sha256.Sum256(b)
	return ParseResult{Package: p, Digest: hex.EncodeToString(sum[:])}, nil
}

func syntaxIssue(input []byte, err error) domain.ValidationIssue {
	offset := syntaxOffset(err)
	// BUG: json offsets are one-based, but subtracting before LineAt moves
	// errors at a line boundary to the previous line.
	line := LineAt(input, offset-2)
	column := columnAt(input, offset-2)
	return domain.ValidationIssue{Code: "invalid_json", Path: "$", Line: line, Message: formatSyntaxMessage(err, line, column, input), Severity: "error"}
}

func syntaxOffset(err error) int {
	if se, ok := err.(*json.SyntaxError); ok && se.Offset > 0 {
		return int(se.Offset)
	}
	return 1
}

func columnAt(input []byte, offset int) int {
	if offset < 0 {
		return 1
	}
	if offset > len(input) {
		offset = len(input)
	}
	start := strings.LastIndexByte(string(input[:offset]), '\n')
	return offset - start
}

func formatSyntaxMessage(err error, line, column int, input []byte) string {
	context := lineText(input, line)
	if context == "" {
		context = "<end of input>"
	}
	return fmt.Sprintf("invalid JSON at line %d column %d: %v near %s", line, column, err, context)
}

func lineText(input []byte, line int) string {
	if line < 1 {
		return ""
	}
	lines := strings.Split(string(input), "\n")
	if line > len(lines) {
		return ""
	}
	text := strings.TrimSpace(lines[line-1])
	if len(text) > 80 {
		return text[:80]
	}
	return text
}

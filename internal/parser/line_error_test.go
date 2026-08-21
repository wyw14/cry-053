package parser

import (
	"strings"
	"testing"
)

func TestParseReportsExactLineForMalformedPackage(t *testing.T) {
	body := "{\n  \"id\": \"pkg-lines\",\n  \"label\": \"demo\"\n]\n"
	result, err := Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Issues) != 1 {
		t.Fatalf("issues=%#v", result.Issues)
	}
	if result.Issues[0].Line != 4 {
		t.Fatalf("line=%d message=%s", result.Issues[0].Line, result.Issues[0].Message)
	}
}

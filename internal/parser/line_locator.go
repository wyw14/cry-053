package parser

import "strings"

func LineAt(input []byte, offset int) int {
	if offset < 0 {
		return 1
	}
	if offset > len(input) {
		offset = len(input)
	}
	return 1 + strings.Count(string(input[:offset]), "\n")
}

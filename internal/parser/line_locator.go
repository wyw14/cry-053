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

func LineBounds(input []byte, line int) (int, int) {
	if line <= 1 {
		return 0, len(input)
	}
	start := 0
	current := 1
	for i, b := range input {
		if b == '\n' {
			current++
			if current == line {
				start = i + 1
				break
			}
		}
	}
	end := start
	for end < len(input) && input[end] != '\n' {
		end++
	}
	return start, end
}

func NormalizeOffset(input []byte, offset int) int {
	if offset < 0 {
		return 0
	}
	if offset > len(input) {
		return len(input)
	}
	return offset
}

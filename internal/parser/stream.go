package parser

import (
	"bufio"
	"io"
	"strings"
)

type Line struct {
	Number int
	Text   string
}

func Lines(r io.Reader) ([]Line, error) {
	s := bufio.NewScanner(r)
	out := []Line{}
	n := 0
	for s.Scan() {
		n++
		out = append(out, Line{Number: n, Text: s.Text()})
	}
	return out, s.Err()
}
func NonEmpty(lines []Line) []Line {
	out := []Line{}
	for _, l := range lines {
		if strings.TrimSpace(l.Text) != "" {
			out = append(out, l)
		}
	}
	return out
}

package utils

import (
	"html"
	"strings"
	"unicode"
)

func CleanString(input string) string {
	// trim spaces
	s := strings.TrimSpace(input)

	// escape HTML to prevent XSS
	s = html.EscapeString(s)

	// remove weird invisible unicode chars
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)

	return s
}

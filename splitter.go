package main

import (
	"unicode"
)

// SplitTokens memecah potongan kode C++ menjadi []string sesuai token/simbol.
func SplitTokens(input string) []string {
	var tokens []string
	var current string

	flush := func() {
		if current != "" {
			tokens = append(tokens, current)
			current = ""
		}
	}

	for _, r := range input {
		if unicode.IsSpace(r) {
			flush()
			continue
		}

		switch r {
		case '=', '+', '-', '*', '/', '(', ')', ';':
			flush()
			tokens = append(tokens, string(r))
		default:
			current += string(r)
		}
	}
	flush()

	return tokens
}
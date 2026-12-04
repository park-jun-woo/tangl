//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what takeNameWord — consume a leading unquoted do argument name (letters, digits, '_'; not starting with a digit)
package parser

import (
	"unicode"
	"unicode/utf8"
)

// takeNameWord consumes, after leading spaces/tabs, an unquoted do argument
// name: one or more Unicode letters, digits, or '_', not starting with a digit
// (the same rule as the KO surface). It returns the name, the rest, and whether
// a name was found.
func takeNameWord(s string) (name string, rest string, ok bool) {
	s = trimStart(s)
	end := 0
	for end < len(s) {
		r, size := utf8.DecodeRuneInString(s[end:])
		if !(unicode.IsLetter(r) || r == '_' || (end > 0 && unicode.IsDigit(r))) {
			break
		}
		end += size
	}
	return s[:end], s[end:], end > 0
}

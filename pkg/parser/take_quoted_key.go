//ff:func feature=tangl type=parser control=sequence
//ff:what takeQuotedKey — consume a leading double-quoted ctx key literal
package parser

import "strings"

// takeQuotedKey consumes a leading double-quoted string literal (a ctx key name
// in a do edge's from/into clause) from s after trimming leading spaces/tabs,
// returning the text between the quotes, the remaining text, and whether a
// well-formed literal was found. There are no escapes: the literal ends at the
// next '"', so a key cannot contain a double quote.
func takeQuotedKey(s string) (key string, rest string, ok bool) {
	s = trimStart(s)
	if !strings.HasPrefix(s, "\"") {
		return "", s, false
	}
	end := strings.Index(s[1:], "\"")
	if end < 0 {
		return "", s, false
	}
	return s[1 : 1+end], s[1+end+1:], true
}

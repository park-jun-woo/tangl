//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what unquotedText — blank out double-quoted string segments of a literal
package parser

// unquotedText returns s with every double-quoted segment (quotes included,
// backslash escapes honored) replaced by a single space, so callers can look
// for syntax tokens that appear outside string values. An unterminated quote
// runs to the end of s.
func unquotedText(s string) string {
	out := make([]byte, 0, len(s))
	inQuote, escaped := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case escaped:
			escaped = false
		case inQuote && c == '\\':
			escaped = true
		case c == '"':
			inQuote = !inQuote
			out = append(out, ' ')
		case !inQuote:
			out = append(out, c)
		}
	}
	return string(out)
}

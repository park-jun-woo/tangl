//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestLiteralHazard — and/or words and backticks outside quotes are hazards; quoted text and plain literals are safe
package parser

import "testing"

func TestLiteralHazard(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"1 or 2", "contains 'or' (one comparison per line: put further conditions in nested '- and …'/'- or …' items, or quote the literal)"},
		{"x and `y`", "contains 'and' (one comparison per line: put further conditions in nested '- and …'/'- or …' items, or quote the literal)"},
		{"1 `y`", "contains a backtick outside a quoted string (a literal cannot hold a name; quote it or use an operand)"},
		{"\"a or `b`\"", ""}, {"android", ""}, {"100", ""},
	} {
		if got := literalHazard(tc.in); got != tc.want {
			t.Errorf("literalHazard(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

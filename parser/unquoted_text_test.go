//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestUnquotedText — double-quoted segments (with escapes, or unterminated) are blanked
package parser

import "testing"

func TestUnquotedText(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"a \"b c\" d", "a    d"}, {"\"x\\\"y\" z", "   z"}, {"a \"open", "a  "}, {"plain", "plain"},
	} {
		if got := unquotedText(tc.in); got != tc.want {
			t.Errorf("unquotedText(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

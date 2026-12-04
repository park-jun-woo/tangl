//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoFrom — absent clause, one and several keys, and the missing-literal errors
package parser

import (
	"reflect"
	"testing"
)

// TestParseDoFrom checks that parseDoFrom leaves text without "from" untouched,
// reads one or several comma-joined literals, and rejects "from" with no
// literal or a comma with no following literal.
func TestParseDoFrom(t *testing.T) {
	ok := []struct {
		in   string
		keys []string
		rest string
	}{
		{" when `X`", nil, " when `X`"},
		{" from \"a\" when", []string{"a"}, "when"},
		{" from \"a\", \"b\" into", []string{"a", "b"}, "into"},
	}
	for _, c := range ok {
		keys, rest, err := parseDoFrom(c.in, 1, "t.md")
		if err != nil || !reflect.DeepEqual(keys, c.keys) || rest != c.rest {
			t.Errorf("%q = %#v, %q, %v", c.in, keys, rest, err)
		}
	}
	for _, in := range []string{" from when", " from \"a\", when"} {
		if _, _, err := parseDoFrom(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}

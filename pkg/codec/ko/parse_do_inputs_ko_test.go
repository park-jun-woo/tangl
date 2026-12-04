//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoInputsKo — single/multiple keys, attached/spaced 로·으로, rest handoff, and every error path
package ko

import (
	"reflect"
	"testing"
)

// TestParseDoInputsKo drives parseDoInputsKo over double-quoted ctx keys joined
// by commas and closed by 로/으로 written attached or spaced, checking the keys and
// the text handed back for the function ref. An unterminated or missing literal,
// a dangling comma, and a missing or glued 로/으로 are errors.
func TestParseDoInputsKo(t *testing.T) {
	ok := []struct {
		in   string
		want []string
		rest string
	}{
		{"\"list\", \"money\" 로 `F`", []string{"list", "money"}, " `F`"},
		{" \"list\",\"money\"로`F`", []string{"list", "money"}, "`F`"},
		{"\"금액\" 으로 `F`", []string{"금액"}, " `F`"},
		{"\"a b\"으로", []string{"a b"}, ""},
	}
	for _, c := range ok {
		got, rest, err := parseDoInputsKo(c.in, 1, "t.md")
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %#v, %q; want %#v, %q", c.in, got, rest, c.want, c.rest)
		}
	}
	for _, in := range []string{
		"\"list",          // unterminated literal
		"\"list\", 로 `F`", // comma not followed by a literal
		"\"list\" `F`",    // missing 로/으로
		"\"list\" 로서 `F`", // 로 glued to other text
		"`list` 로 `F`",    // backtick name instead of a literal
	} {
		if _, _, err := parseDoInputsKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}

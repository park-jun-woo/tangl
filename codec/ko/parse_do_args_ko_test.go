//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoArgsKo — no-argument, attached/spaced 을·를, 로/으로, single/multiple argument forms and every error path
package ko

import (
	"reflect"
	"testing"
)

// TestParseDoArgsKo drives parseDoArgsKo over the text after a do edge's
// function ref: an empty or particle-only tail yields no arguments; 을/를 may be
// attached or spaced, and the closing 로/으로 likewise; arguments are
// comma-separated backtick names. An unterminated backtick, a comma not followed
// by a backtick name, a missing 을/를 or 로/으로, and leftover text are errors.
func TestParseDoArgsKo(t *testing.T) {
	ok := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{" 을", nil},
		{"을 `list`, `money` 로", []string{"list", "money"}},
		{" 를 `list`,`money`로", []string{"list", "money"}},
		{"을 `금액` 으로", []string{"금액"}},
		{"을`a`, `b`, `c d`으로", []string{"a", "b", "c d"}},
	}
	for _, c := range ok {
		got, err := parseDoArgsKo(c.in, 1, "t.md")
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %#v, want %#v", c.in, got, c.want)
		}
	}
	bad := []string{
		"을 `list",              // unterminated backtick
		"을 `list`, 로",          // comma not followed by a backtick name
		"을 `list`, `money` 여분", // trailing text after the list
		" 여분텍스트",               // trailing text with no argument
		" `list` 로",            // argument list without 을/를
		"을 `list`",             // argument list without 로/으로
	}
	for _, in := range bad {
		if _, err := parseDoArgsKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}

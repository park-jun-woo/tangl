//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseLiteralListKo — comma lists with quoted items; empty items, inner commas, and bad items rejected
package ko

import (
	"testing"
)

func TestParseLiteralListKo(t *testing.T) {
	cases := []struct {
		in, want string
		bad      bool
	}{
		{`A, "B C", D`, "A, B C, D", false},
		{"A", "A", false},
		{"A,,B", "", true},
		{`A, "B, C"`, "", true},
		{"A, 650 만", "", true},
	}
	for _, c := range cases {
		got, err := parseLiteralListKo(c.in, 1, "t.md")
		if (err != nil) != c.bad || got != c.want {
			t.Errorf("parseLiteralListKo(%q) = %q, %v; want %q, bad=%v", c.in, got, err, c.want, c.bad)
		}
	}
}

//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestCompareLiteralKo — value-less operators, missing values, lists, and single literals
package ko

import (
	"testing"
)

func TestCompareLiteralKo(t *testing.T) {
	cases := []struct {
		op, lit, want string
		bad           bool
	}{
		{"is empty", "", "", false},
		{"is not empty", "x", "", true},
		{"equals", "", "", true},
		{"is in", `A, "B C"`, "A, B C", false},
		{"equals", `"VIP 고객"`, "VIP 고객", false},
		{"equals", "650 만", "", true},
	}
	for _, c := range cases {
		got, err := compareLiteralKo(c.op, c.lit, 1, "t.md")
		if (err != nil) != c.bad || got != c.want {
			t.Errorf("compareLiteralKo(%q, %q) = %q, %v; want %q, bad=%v", c.op, c.lit, got, err, c.want, c.bad)
		}
	}
}

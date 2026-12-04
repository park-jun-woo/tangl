//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestSplitLiteralListKo — split at commas outside double quotes
package ko

import (
	"reflect"
	"testing"
)

func TestSplitLiteralListKo(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"A, B", []string{"A", " B"}},
		{`"A, B", C`, []string{`"A, B"`, " C"}},
		{"", []string{""}},
		{"A,", []string{"A", ""}},
	}
	for _, c := range cases {
		if got := splitLiteralListKo(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitLiteralListKo(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

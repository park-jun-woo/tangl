//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestIsMalformedTanglHeader — near-miss tangl headers are flagged while valid headers and ordinary lines are not
package parser

import "testing"

func TestIsMalformedTanglHeader(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"## tangl:Rules", false}, {"##tangl:Rules", true}, {"### tangl:Rules", true},
		{"# tangl:Rules", true}, {"## Tangl:Rules", true}, {"##  tangl:Rules", true},
		{"## tangl:", true}, {"## tangl :X", true}, {"## tangle", false}, {"## tanglX", false},
		{"## Notes", false}, {"tangl:Rules", false}, {"", false},
	} {
		if got := isMalformedTanglHeader(tc.in); got != tc.want {
			t.Errorf("isMalformedTanglHeader(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

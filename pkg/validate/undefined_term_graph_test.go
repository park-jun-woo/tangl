//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestUndefinedTermGraph — an undefined explicit term violates; an inferred or defined one does not
package validate

import "testing"

func TestUndefinedTermGraph(t *testing.T) {
	cases := []struct {
		f    termFact
		want bool
	}{
		{termFact{Defined: false, Explicit: true}, true},
		{termFact{Defined: false, Explicit: false}, false},
		{termFact{Defined: true, Explicit: true}, false},
		{termFact{Defined: true, Explicit: false}, false},
	}
	for _, c := range cases {
		if got := violates(undefinedTermGraph(), c.f); got != c.want {
			t.Errorf("violates(%+v) = %v, want %v", c.f, got, c.want)
		}
	}
}

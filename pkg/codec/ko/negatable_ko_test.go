//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestNegatableKo — boolean flags and operators with a negated Korean phrase
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestNegatableKo(t *testing.T) {
	cases := []struct {
		c    ast.Compare
		adn  bool
		want bool
	}{
		{ast.Compare{Field: "f", Op: "equals", Value: "true"}, false, true},
		{ast.Compare{Field: "f", Op: "equals", Value: "true", Rhs: ast.SpecRef{Steps: []string{"g"}}}, false, true},
		{ast.Compare{Field: "f", Op: "is greater than", Value: "1"}, false, true},
		{ast.Compare{Field: "f", Op: "is greater than", Value: "1"}, true, true},
		{ast.Compare{Field: "f", Op: "is empty"}, false, false},
		{ast.Compare{Field: "f", Op: "is empty"}, true, false},
	}
	for i, c := range cases {
		if got := negatableKo(c.c, c.adn); got != c.want {
			t.Errorf("case %d: negatableKo(%+v, %v) = %v, want %v", i, c.c, c.adn, got, c.want)
		}
	}
}

//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestNodeCarriesPredicateProps — nodeCarriesPredicateProps holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestNodeCarriesPredicateProps(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{bindingFact{Node: ast.Node{Grounds: []string{"g"}}}, true}, {bindingFact{Node: ast.Node{Name: "n"}}, false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := nodeCarriesPredicateProps(ctx, nil); got != c.want {
			t.Errorf("nodeCarriesPredicateProps(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}

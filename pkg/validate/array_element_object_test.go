//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestArrayElementObject — arrayElementObject holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestArrayElementObject(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{nestingFact{Depth: 3, Parent: ast.ArrayArg, Kind: ast.ObjectArg}, true}, {nestingFact{Depth: 3, Parent: ast.ObjectArg, Kind: ast.ObjectArg}, false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := arrayElementObject(ctx, nil); got != c.want {
			t.Errorf("arrayElementObject(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}

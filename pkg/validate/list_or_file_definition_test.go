//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestListOrFileDefinition — listOrFileDefinition holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestListOrFileDefinition(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{ast.Definition{Kind: ast.FileSpecDef}, true}, {ast.Definition{Kind: ast.ConstDef}, false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := listOrFileDefinition(ctx, nil); got != c.want {
			t.Errorf("listOrFileDefinition(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}

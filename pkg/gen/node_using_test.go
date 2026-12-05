//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestNodeUsing — own using wins; a resolvable checking clause has none; otherwise the Rules entry's using, or nil
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestNodeUsing(t *testing.T) {
	ruleRef := &ast.Ref{Alias: "auth", Name: "Verify"}
	own := &ast.Ref{Name: "local"}
	gc := &genContext{
		Doc: &ast.Document{Cases: []ast.Case{{Name: "here"}}},
		Rules: map[string]ast.InlineRule{
			"n":    {Name: "n", Using: ruleRef},
			"expr": {Name: "expr", Cond: ast.Compare{Field: "x", Op: "is empty"}},
		},
	}
	cases := []struct {
		name string
		n    ast.Node
		want *ast.Ref
	}{
		{"own using", ast.Node{Name: "n", Using: own}, own},
		{"alias checking", ast.Node{Name: "n", Checking: &ast.Ref{Alias: "a", Name: "x"}}, nil},
		{"local checking", ast.Node{Name: "n", Checking: &ast.Ref{Name: "here"}}, nil},
		{"unresolved checking falls to the rule", ast.Node{Name: "n", Checking: &ast.Ref{Name: "elsewhere"}}, ruleRef},
		{"rule using", ast.Node{Name: "n"}, ruleRef},
		{"expression rule", ast.Node{Name: "expr"}, nil},
		{"plain", ast.Node{Name: "p"}, nil},
	}
	for _, c := range cases {
		if got := nodeUsing(gc, c.n); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

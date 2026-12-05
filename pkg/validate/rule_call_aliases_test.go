//ff:func feature=tangl type=validator control=sequence
//ff:what TestRuleCallAliases — uses alias, predicate calls, value calls in compare and exists, unqualified skipped
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRuleCallAliases(t *testing.T) {
	r := ast.InlineRule{
		Using: &ast.Ref{Alias: "u", Name: "F"},
		Cond: ast.Logic{Op: "and", Terms: []ast.Expr{
			ast.Call{Fn: ast.Ref{Alias: "p", Name: "F"}},
			ast.Call{Fn: ast.Ref{Name: "local"}},
			ast.Compare{Lhs: ast.Call{Fn: ast.Ref{Alias: "l", Name: "F"}}, Rhs: ast.Call{Fn: ast.Ref{Alias: "r", Name: "F"}}},
			ast.Exists{Source: ast.Call{Fn: ast.Ref{Alias: "s", Name: "F"}}},
		}},
	}
	if got := ruleCallAliases(r); !reflect.DeepEqual(got, []string{"u", "p", "l", "r", "s"}) {
		t.Fatalf("got %v", got)
	}
	if got := ruleCallAliases(ast.InlineRule{Using: &ast.Ref{Name: "F"}}); got != nil {
		t.Fatalf("unqualified: %v", got)
	}
}

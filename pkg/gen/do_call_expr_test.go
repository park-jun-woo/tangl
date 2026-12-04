//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestDoCallExpr — argument-free, qualified and quoted ctx-key argument call forms
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestDoCallExpr checks that a do edge without arguments keeps the fn(t.Ctx())
// call, that ctx-key arguments follow t.Ctx() as Go string literals in order,
// and that a name needing escapes is quoted by strconv.Quote.
func TestDoCallExpr(t *testing.T) {
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Func: &ast.Ref{Name: "doWork"}}, "doWork(t.Ctx())"},
		{ast.Exec{Func: &ast.Ref{Alias: "math", Name: "Sum"}, Args: []string{"list", "money"}}, `math.Sum(t.Ctx(), "list", "money")`},
		{ast.Exec{Func: &ast.Ref{Name: "f"}, Args: []string{`a "b"`, "금액"}}, `f(t.Ctx(), "a \"b\"", "금액")`},
	}
	for _, c := range cases {
		if got := doCallExpr(c.e); got != c.want {
			t.Errorf("doCallExpr(%+v) = %s, want %s", c.e, got, c.want)
		}
	}
}

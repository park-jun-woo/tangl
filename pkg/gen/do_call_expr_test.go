//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestDoCallExpr — local and qualified do/undo calls pass t.Ctx() and empty specs
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestDoCallExpr checks that a do or undo edge calls its host function in the
// func(toulmin.Context, toulmin.Specs) error signature with empty specs, for a
// local and an alias-qualified reference.
func TestDoCallExpr(t *testing.T) {
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "doWork"}}, "doWork(t.Ctx(), nil)"},
		{ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "math", Name: "Reset"}}, "math.Reset(t.Ctx(), nil)"},
	}
	for _, c := range cases {
		if got := doCallExpr(c.e); got != c.want {
			t.Errorf("doCallExpr(%+v) = %s, want %s", c.e, got, c.want)
		}
	}
}

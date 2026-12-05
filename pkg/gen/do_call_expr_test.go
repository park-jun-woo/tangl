//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestDoCallExpr — local and qualified do/undo calls pass the given ctx expression and empty specs; a keyword alias uses its import name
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
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "doWork"}}, "doWork(ctx, nil)"},
		{ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "math", Name: "Reset"}}, "math.Reset(ctx, nil)"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}}, "errorpkg.Response(ctx, nil)"},
	}
	for _, c := range cases {
		if got := doCallExpr(c.e, "ctx"); got != c.want {
			t.Errorf("doCallExpr(%+v) = %s, want %s", c.e, got, c.want)
		}
	}
}

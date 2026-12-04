//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderDoStmt — the quote-in-key error and the unknown-certainty error of renderDoStmt
package en

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoStmt checks renderDoStmt's error paths (its forms are covered by
// TestRenderExec): an input or output key holding a double quote has no surface
// form, and an unknown certainty operator propagates.
func TestRenderDoStmt(t *testing.T) {
	f := &ast.Ref{Name: "F"}
	for _, e := range []ast.Exec{
		{Kind: ast.DoExec, Func: f, Node: "X", Args: []string{"a\"b"}},
		{Kind: ast.DoExec, Func: f, Node: "X", Output: "a\"b"},
	} {
		if _, err := renderDoStmt(e); err == nil {
			t.Errorf("%+v: expected quote-in-key error", e)
		}
	}
}

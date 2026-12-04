//ff:func feature=tangl type=codegen control=sequence
//ff:what doCallExpr — the Go call expression of a do/undo edge: fn(t.Ctx(), nil)
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// doCallExpr renders a do or undo edge's host call in the do/undo signature
// func(toulmin.Context, toulmin.Specs) error: the function selector applied to
// t.Ctx() and empty specs (nil). A do edge carrying arguments/output never reaches
// here — checkDoSpecs rejects it, because how they become Specs is not decided.
func doCallExpr(e ast.Exec) string {
	return refSelector(e.Func) + "(t.Ctx(), nil)"
}

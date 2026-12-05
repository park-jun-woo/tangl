//ff:func feature=tangl type=codegen control=sequence
//ff:what doCallExpr — the Go call expression of a do/undo statement: fn(<ctx>, nil)
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// doCallExpr renders a do or undo statement's host call in the do signature
// func(toulmin.Context, toulmin.Specs) error: the function selector applied to
// the context expression ctx ("ctx" in a do body) and empty specs (nil). A do
// carrying arguments/output never reaches here — checkDoSpecs rejects it,
// because how they become Specs is not decided.
func doCallExpr(e ast.Exec, ctx string) string {
	return refSelector(e.Func) + "(" + ctx + ", nil)"
}

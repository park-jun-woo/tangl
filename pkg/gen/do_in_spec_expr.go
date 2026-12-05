//ff:func feature=tangl type=codegen control=selection
//ff:what doInSpecExpr — the toulmin.InSpec literal of one do argument (ctx path, string, or int64 number)
package gen

import (
	"strconv"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// doInSpecExpr renders one do argument as a toulmin.InSpec literal: a ctx
// reference becomes Path (doSpecPath), a string literal Value: "…", and a number
// Value: int64(n) — checkDoSpecs has already verified n fits int64.
func doInSpecExpr(a ast.DoArg) string {
	head := "toulmin.InSpec{Name: " + strconv.Quote(a.Name) + ", "
	switch a.Kind {
	case ast.CtxArg:
		return head + "Path: " + doSpecPath(a.Value, a.Sub) + "}"
	case ast.NumberArg:
		return head + "Value: int64(" + a.Value + ")}"
	default:
		return head + "Value: " + strconv.Quote(a.Value) + "}"
	}
}

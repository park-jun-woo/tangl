//ff:func feature=tangl type=codegen control=sequence
//ff:what doInSpecExpr — the toulmin.InSpec literal of one argument (top-level ctx path, or a literal/object/array Value)
package gen

import (
	"strconv"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// doInSpecExpr renders one do or rule argument as a toulmin.InSpec literal: a
// top-level ctx reference becomes Path (doSpecPath), read by toulmin when the
// input is asked for; any other value becomes Value: argValueExpr(a, ctxExpr)
// — a string, an int64 number, or a map[string]any/[]any whose nested ctx
// references are read through ctxExpr when the literal is evaluated.
func doInSpecExpr(a ast.DoArg, ctxExpr string) string {
	head := "toulmin.InSpec{Name: " + strconv.Quote(a.Name) + ", "
	if a.Kind == ast.CtxArg {
		return head + "Path: " + doSpecPath(a.Value, a.Sub) + "}"
	}
	return head + "Value: " + argValueExpr(a, ctxExpr) + "}"
}

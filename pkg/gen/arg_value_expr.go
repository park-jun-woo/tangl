//ff:func feature=tangl type=codegen control=selection pattern=recursive
//ff:what argValueExpr — the Go value expression of an argument value (literal, bool, nil, nested ctx read, map[string]any, []any)
package gen

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// argValueExpr renders an argument value as a Go expression: a string literal
// as a quoted string, a number as int64(n) or float64(f) (numberGoExpr;
// checkDoSpecs/checkRuleArgs have already rejected a number with no Go value),
// true/false as is, null as nil, an object as map[string]any{"name": value,
// …} and an array as []any{value, …} in source order, and a ctx reference — only
// reachable inside an object or array, a top-level one is an InSpec Path — as
// a call tanglCtxArg(ctxExpr, "key"[, "sub"]) that reads the ctx path when the
// enclosing expression is evaluated (missing → nil).
func argValueExpr(a ast.DoArg, ctxExpr string) string {
	switch a.Kind {
	case ast.CtxArg:
		steps := strconv.Quote(a.Value)
		if a.Sub != "" {
			steps += ", " + strconv.Quote(a.Sub)
		}
		return "tanglCtxArg(" + ctxExpr + ", " + steps + ")"
	case ast.NumberArg:
		expr, _ := numberGoExpr(a.Value) // checkDoSpecs/checkRuleArgs reject an invalid number first
		return expr
	case ast.BoolArg:
		return a.Value
	case ast.NullArg:
		return "nil"
	case ast.ObjectArg:
		parts := make([]string, 0, len(a.Items))
		for _, it := range a.Items {
			parts = append(parts, strconv.Quote(it.Name)+": "+argValueExpr(it, ctxExpr))
		}
		return "map[string]any{" + strings.Join(parts, ", ") + "}"
	case ast.ArrayArg:
		parts := make([]string, 0, len(a.Items))
		for _, it := range a.Items {
			parts = append(parts, argValueExpr(it, ctxExpr))
		}
		return "[]any{" + strings.Join(parts, ", ") + "}"
	default:
		return strconv.Quote(a.Value)
	}
}

//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what doCallExpr — the Go call expression of a do edge: fn(t.Ctx()[, "arg", ...])
package gen

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// doCallExpr renders a do edge's host call: the function selector applied to
// t.Ctx() followed by each ctx-key argument as a Go string literal, in source
// order — fn(t.Ctx(), "list", "money"). An argument names the ctx key the host
// function reads; it is passed as an address, never as a value. With no
// arguments the call is the argument-free fn(t.Ctx()), unchanged from before.
func doCallExpr(e ast.Exec) string {
	parts := []string{"t.Ctx()"}
	for _, a := range e.Args {
		parts = append(parts, strconv.Quote(a))
	}
	return refSelector(e.Func) + "(" + strings.Join(parts, ", ") + ")"
}

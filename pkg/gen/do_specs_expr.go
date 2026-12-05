//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what doSpecsExpr — the toulmin.Specs argument of a do call (nil without arguments/outputs)
package gen

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// doSpecsExpr renders the specs a do statement passes to its host function:
// nil when it has neither arguments nor outputs, else a toulmin.Specs literal
// with one toulmin.InSpec per argument in source order (doInSpecExpr, nested
// ctx references read through ctxExpr) followed by one toulmin.OutSpec per
// output in source order, naming the output and its ctx path. The literal is
// built at the call, so nested ctx references are read at call time.
func doSpecsExpr(e ast.Exec, ctxExpr string) string {
	if len(e.Args) == 0 && len(e.Outputs) == 0 {
		return "nil"
	}
	parts := make([]string, 0, len(e.Args)+len(e.Outputs))
	for _, a := range e.Args {
		parts = append(parts, doInSpecExpr(a, ctxExpr))
	}
	for _, o := range e.Outputs {
		parts = append(parts, "toulmin.OutSpec{Name: "+strconv.Quote(o.Name)+", Path: "+doSpecPath(o.Key, o.Sub)+"}")
	}
	return "toulmin.Specs{" + strings.Join(parts, ", ") + "}"
}

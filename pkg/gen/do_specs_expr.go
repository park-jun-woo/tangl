//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what doSpecsExpr — the toulmin.Specs argument of a do call (nil without arguments/output)
package gen

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// doSpecsExpr renders the specs a do statement passes to its host function:
// nil when it has neither arguments nor an output, else a toulmin.Specs literal
// with one toulmin.InSpec per argument in source order (doInSpecExpr) followed
// by a toulmin.OutSpec naming the output and its ctx path.
func doSpecsExpr(e ast.Exec) string {
	if len(e.Args) == 0 && e.Output == nil {
		return "nil"
	}
	parts := make([]string, 0, len(e.Args)+1)
	for _, a := range e.Args {
		parts = append(parts, doInSpecExpr(a))
	}
	if o := e.Output; o != nil {
		parts = append(parts, "toulmin.OutSpec{Name: "+strconv.Quote(o.Name)+", Path: "+doSpecPath(o.Key, o.Sub)+"}")
	}
	return "toulmin.Specs{" + strings.Join(parts, ", ") + "}"
}

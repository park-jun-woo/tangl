//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what checkDoSpecs — reject a do edge with inputs/output, whose Specs encoding is not decided yet
package gen

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// checkDoSpecs returns an error for the first do edge of a node that carries
// inputs (Args) or an output key. Such an edge must hand its ctx keys to the
// host function as toulmin.Specs, and how gen builds those Specs is not decided
// yet, so gen stops explicitly instead of dropping the keys. An edge without
// them is called with empty specs (doCallExpr).
func checkDoSpecs(caseName, nodeName string, execs []ast.Exec) error {
	for _, e := range execs {
		if e.Kind == ast.DoExec && (len(e.Args) > 0 || e.Output != "") {
			return fmt.Errorf("gen: case %q node %q line %d: do %s has inputs %q / output %q; generating their toulmin.Specs is not supported yet",
				caseName, nodeName, e.Line, refSelector(e.Func), e.Args, e.Output)
		}
	}
	return nil
}

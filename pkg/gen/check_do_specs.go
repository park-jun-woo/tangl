//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what checkDoSpecs — reject a do edge with arguments/output, whose Specs encoding is not decided yet
package gen

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// checkDoSpecs returns an error for the first do edge of a node that carries
// named arguments or an output. Such an edge must hand them to the host
// function as toulmin.Specs, and how gen builds those Specs is not decided yet,
// so gen stops explicitly instead of dropping them. An edge without them is
// called with empty specs (doCallExpr).
func checkDoSpecs(caseName, nodeName string, execs []ast.Exec) error {
	for _, e := range execs {
		if e.Kind == ast.DoExec && (len(e.Args) > 0 || e.Output != nil) {
			return fmt.Errorf("gen: case %q node %q line %d: do %s has arguments/output; generating their toulmin.Specs is not supported yet",
				caseName, nodeName, e.Line, refSelector(e.Func))
		}
	}
	return nil
}

//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what checkDoSpecs — reject a do statement with arguments/output, whose Specs encoding is not decided yet
package gen

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// checkDoSpecs returns an error for the first do statement of execs that
// carries named arguments or an output. Such a statement must hand them to the
// host function as toulmin.Specs, and how gen builds those Specs is not
// decided yet, so gen stops explicitly instead of dropping them. A statement
// without them is called with empty specs (doCallExpr). owner names the body in
// the message (e.g. `provides "x"`, `internal`).
func checkDoSpecs(owner string, execs []ast.Exec) error {
	for _, e := range execs {
		if e.Kind == ast.DoExec && (len(e.Args) > 0 || e.Output != nil) {
			return fmt.Errorf("gen: %s line %d: do %s has arguments/output; generating their toulmin.Specs is not supported yet",
				owner, e.Line, refSelector(e.Func))
		}
	}
	return nil
}

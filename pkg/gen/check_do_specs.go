//ff:func feature=tangl type=codegen control=iteration dimension=2
//ff:what checkDoSpecs — gen-time range check: every number argument of a do statement must fit int64
package gen

import (
	"fmt"
	"strconv"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// checkDoSpecs returns an error for the first number argument of a do
// statement in execs that does not fit int64. gen hands a number literal to the
// host as toulmin.InSpec{Value: int64(n)} (doSpecsExpr), so a value the parser
// accepted (decimal digits only) but int64 cannot hold is stopped here instead
// of failing to compile. owner names the body in the message (e.g.
// `provides "x"`, `internal`).
func checkDoSpecs(owner string, execs []ast.Exec) error {
	for _, e := range execs {
		for _, a := range e.Args {
			if a.Kind != ast.NumberArg {
				continue
			}
			if _, err := strconv.ParseInt(a.Value, 10, 64); err != nil {
				return fmt.Errorf("gen: %s line %d: do %s argument %q: number %s does not fit int64",
					owner, e.Line, refSelector(e.Func), a.Name, a.Value)
			}
		}
	}
	return nil
}

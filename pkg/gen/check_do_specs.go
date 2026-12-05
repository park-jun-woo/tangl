//ff:func feature=tangl type=codegen control=iteration dimension=2
//ff:what checkDoSpecs — gen-time range check: every number in a do statement's arguments (nested ones too) must fit int64
package gen

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// checkDoSpecs returns an error for the first do argument in execs whose value
// holds a number that does not fit int64 (oversizedNumber — the argument itself
// or any element/field of its object/array value). gen hands a number literal
// to the host as int64(n) (doSpecsExpr), so a value the parser accepted
// (decimal digits only) but int64 cannot hold is stopped here instead of
// failing to compile. owner names the body in the message (e.g. `provides
// "x"`, `internal`); the message names the top-level argument.
func checkDoSpecs(owner string, execs []ast.Exec) error {
	for _, e := range execs {
		for _, a := range e.Args {
			if n, bad := oversizedNumber(a); bad {
				return fmt.Errorf("gen: %s line %d: do %s argument %q: number %s does not fit int64",
					owner, e.Line, refSelector(e.Func), a.Name, n)
			}
		}
	}
	return nil
}

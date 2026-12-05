//ff:func feature=tangl type=validator control=iteration dimension=2
//ff:what unguardedDoWarnings — warns about internal-body do statements with no once guard
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// unguardedDoWarnings warns about every do statement in a tangl:Internal body
// (an `every` tick or an `on` event, both of which fire repeatedly) that has
// no `once` guard (spec §tick idempotency requirement). A do statement of
// another kind is a Validate error, not a lint subject.
func unguardedDoWarnings(doc *ast.Document) []string {
	var warnings []string
	for _, in := range doc.Internals {
		for _, e := range in.Execs {
			if e.Kind != ast.DoExec || e.Once {
				continue
			}
			warnings = append(warnings, fmt.Sprintf(
				"%s:%d: warning: %s: do %s has no once guard and runs on every tangl:Internal trigger",
				doc.Path, e.Line, internalOwner(in), refString(e.Func)))
		}
	}
	return warnings
}

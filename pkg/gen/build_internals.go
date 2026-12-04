//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what buildInternals — renders every tangl:Internal entry in document order
package gen

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// buildInternals renders every tangl:Internal entry — an "on" event
// handler or an "every" tick runner — in document order, stopping at the
// first "every" entry whose interval gen cannot schedule.
func buildInternals(w *strings.Builder, doc *ast.Document) error {
	for i, in := range doc.Internals {
		if in.Kind != ast.EveryTick {
			renderInternalOn(w, in, i)
			continue
		}
		if err := renderInternalEvery(w, in, i); err != nil {
			return err
		}
	}
	return nil
}

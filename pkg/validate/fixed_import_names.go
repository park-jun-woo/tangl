//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what fixedImportNames — the non-See import names gen may bind for doc (toulmin, tangl, time, expression-rule imports)
package validate

import (
	"sort"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// fixedImportNames returns, sorted, a superset of the standard and toolchain
// import names gen binds for doc: toulmin and tangl always, time when an
// `every` trigger exists, fmt/reflect/strconv/strings whenever the document
// has an expression rule (gen gates them on finer per-operator flags).
// Over-approximating only forbids a few more names; it never lets a real
// collision through.
func fixedImportNames(doc *ast.Document) []string {
	set := map[string]bool{"toulmin": true, "tangl": true}
	for _, in := range doc.Internals {
		if in.Kind == ast.EveryTick {
			set["time"] = true
		}
	}
	for _, r := range doc.Rules {
		if r.Cond != nil {
			set["fmt"], set["reflect"], set["strconv"], set["strings"] = true, true, true, true
		}
	}
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

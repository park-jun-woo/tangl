//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what importNames — a superset of the file-scope names gen's import block binds for doc
package validate

import (
	"sort"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// importNames returns a sorted superset of importNames(doc): toulmin and
// tangl always, time when an `every` trigger exists, fmt/reflect/strconv/
// strings whenever the document has an expression rule (gen gates them on
// finer per-operator flags), and every See alias. Over-approximating only
// forbids a few more names; it never lets a real collision through.
func importNames(doc *ast.Document) []string {
	set := map[string]bool{"toulmin": true, "tangl": true}
	for _, in := range doc.Internals {
		set["time"] = set["time"] || in.Kind == ast.EveryTick
	}
	for _, r := range doc.Rules {
		if r.Cond != nil {
			set["fmt"], set["reflect"], set["strconv"], set["strings"] = true, true, true, true
		}
	}
	for _, s := range doc.Sees {
		set[s.Alias] = true
	}
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

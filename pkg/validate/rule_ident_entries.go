//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what ruleIdentEntries — the package-level function identifiers gen emits for expression rules
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// ruleIdentEntries lists the function identifier gen emits for every usable
// tangl:Rules expression entry (a `uses` entry emits nothing).
func ruleIdentEntries(doc *ast.Document) []goIdentEntry {
	var out []goIdentEntry
	for _, r := range doc.Rules {
		if r.Using != nil || isNameless(r.Name) {
			continue
		}
		out = append(out, goIdentEntry{Ident: goIdent(r.Name), Owner: fmt.Sprintf("rule %q", r.Name), Line: r.Line})
	}
	return out
}

//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what funcAliasKindErrs — rejects a function called through an alias that names a TANGL package (TGV-028)
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// funcAliasKindErrs reports every function call of doc (funcAliasSites)
// whose alias names a TANGL package (a key of tanglCases): a TANGL package
// offers cases to judge, not functions, so only a Go-package alias can be
// called (TGV-028).
func funcAliasKindErrs(doc *ast.Document, tanglCases map[string]map[string]bool) []error {
	var errs []error
	for _, s := range funcAliasSites(doc) {
		if _, isTangl := tanglCases[s.Alias]; isTangl {
			errs = append(errs, errAt(doc.Path, s.Line, diag.CodeRefKind, "%s calls a function through %q, which names a TANGL package, not a Go package", s.Owner, s.Alias))
		}
	}
	return errs
}

//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what buildImports — assembles a one-document package file's full import list (its own and its inline helpers')
package gen

import "slices"

// buildImports assembles the import list of a file that carries the shared
// helpers itself (a one-document package): the document's own imports
// (docImports) followed by each import of its helpers (helperImports) not
// already among them — toulmin and strconv can be both.
func buildImports(gc *genContext) []importSpec {
	specs := docImports(gc)
	for _, h := range helperImports(gc.Flags) {
		if !slices.Contains(specs, h) {
			specs = append(specs, h)
		}
	}
	return specs
}

//ff:func feature=tangl type=validator control=sequence
//ff:what checkPackageIdents — rejects names whose generated package-level Go identifiers collide or hit reserved ones
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// checkPackageIdents predicts every package-level identifier gen emits
// (cases, Definitions, expression rules, endpoints, Internal runners) and
// rejects any that collides with another one, with a Go keyword, with a
// predeclared identifier generated code uses, with an import name or with a
// generated helper — each would make the generated file fail to compile.
func checkPackageIdents(doc *ast.Document) []error {
	entries := packageReservedEntries(doc)
	entries = append(entries, ruleIdentEntries(doc)...)
	entries = append(entries, defIdentEntries(doc)...)
	entries = append(entries, caseIdentEntries(doc)...)
	entries = append(entries, endpointIdentEntries(doc)...)
	entries = append(entries, internalIdentEntries(doc)...)
	return reportIdentCollisions(doc.Path, "", entries)
}

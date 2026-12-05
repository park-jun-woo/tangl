//ff:func feature=tangl type=validator control=sequence
//ff:what packageDeclEntries — every package-level identifier gen declares for a document (definitions, cases, endpoints, internals)
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// packageDeclEntries lists, in this order, the package-level identifiers gen
// declares for doc: its Definitions, cases, endpoints and
// Internal runners. They share one Go package block with the declarations of
// every other document of the same TANGL package (PackageIdentCollisions).
func packageDeclEntries(doc *ast.Document) []goIdentEntry {
	entries := defIdentEntries(doc)
	entries = append(entries, caseIdentEntries(doc)...)
	entries = append(entries, endpointIdentEntries(doc)...)
	return append(entries, internalIdentEntries(doc)...)
}

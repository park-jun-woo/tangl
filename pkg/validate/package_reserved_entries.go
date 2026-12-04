//ff:func feature=tangl type=validator control=sequence
//ff:what packageReservedEntries — identifiers a generated file's package scope already uses (keywords, predeclared, imports, helpers)
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
)

// packageReservedEntries lists every identifier a tangl name must not turn
// into at the generated file's package scope: Go keywords, the predeclared
// identifiers generated code itself relies on (shadowing them breaks its
// signatures and helpers), the import names gen binds for doc, and gen's
// shared tangl* helper functions.
func packageReservedEntries(doc *ast.Document) []goIdentEntry {
	predeclared := []string{"any", "append", "bool", "error", "false", "float64", "int", "len", "nil", "panic", "string", "true"}
	out := reservedEntries("Go keyword", goKeywords())
	out = append(out, reservedEntries("predeclared identifier", predeclared)...)
	out = append(out, reservedEntries("import", importNames(doc))...)
	return append(out, reservedEntries("generated helper", helperNames())...)
}

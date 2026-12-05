//ff:type feature=tangl type=model
//ff:what tanglPackage — one checked TANGL package directory with the documents registry read from it
package tango

import "github.com/park-jun-woo/tangl/pkg/ast"

// tanglPackage is one directory Translate was given (Dir, as given) with the
// ASTs registry.CheckPackage read from it (Docs, file name order).
type tanglPackage struct {
	Dir  string
	Docs []*ast.Document
}

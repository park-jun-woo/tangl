//ff:func feature=tangl type=codegen control=sequence
//ff:what GenerateWithOptions — emit the document as one self-contained formatted Go file (a one-document package)
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// GenerateWithOptions generates the Go file of doc as a one-document package:
// the file carries the shared tangl* helpers it needs itself
// (generateDocument with inline helpers). The documents of a package of more
// than one document are generated together with GeneratePackage, which writes
// the helpers once.
func GenerateWithOptions(doc *ast.Document, opts GenerateOptions) (string, error) {
	return generateDocument(doc, opts, true)
}

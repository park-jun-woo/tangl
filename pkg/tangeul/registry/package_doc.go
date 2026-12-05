//ff:type feature=tangl type=model
//ff:what packageDoc — one document of a TANGL package as the package check read it, with its resolved TANGL-package references
package registry

import "github.com/park-jun-woo/tangl/pkg/ast"

// packageDoc is one document of a tanglPackage: Path is the document path as
// the package check reports it (the package directory as given joined with
// the file name), AST the parsed document, and Tangl maps each See alias of
// the document whose path names a TANGL package (isTanglPackageDir) to that
// package. A See alias absent from Tangl names a Go package.
type packageDoc struct {
	Path  string
	AST   *ast.Document
	Tangl map[string]*tanglPackage
}

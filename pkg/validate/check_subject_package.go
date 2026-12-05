//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what checkSubjectPackage — rejects a Subject whose generated Go package name is a keyword or main
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// checkSubjectPackage rejects a tangl:Subject whose generated package clause
// cannot build: a Go keyword (`package type`) or "main" (a main package
// without func main).
func checkSubjectPackage(doc *ast.Document) []error {
	pkg := packageName(doc.Subject)
	if pkg == "main" {
		return []error{errAt(doc.Path, 0, diag.CodeSubjectPackage, "subject %q becomes Go package name %q, which needs a func main gen does not emit", doc.Subject, pkg)}
	}
	for _, kw := range goKeywords() {
		if pkg == kw {
			return []error{errAt(doc.Path, 0, diag.CodeSubjectPackage, "subject %q becomes Go package name %q, which is a Go keyword", doc.Subject, pkg)}
		}
	}
	return nil
}

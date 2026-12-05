//ff:func feature=tangl type=util control=sequence
//ff:what readDocument — one document's AST, or its problems as diagnostics: the parse diagnostics, else TGV-032
package registry

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// readDocument reads the document at path (loadDocument). A document that
// cannot be read yields no AST but diagnostics: the parse diagnostics the
// error carries (TGP, positioned), or else one TGV-032 at path naming the
// error (an unreadable file, a broken .geul stream).
func readDocument(path string) (*ast.Document, diag.List) {
	d, err := loadDocument(path)
	if err == nil {
		return d, nil
	}
	if list, ok := diag.FromError(err); ok {
		return nil, list
	}
	return nil, diag.List{diag.Errorf(diag.CodePackageLoad, path, 0, "cannot read TANGL document: %v", err)}
}

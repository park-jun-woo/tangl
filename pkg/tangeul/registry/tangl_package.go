//ff:type feature=tangl type=model
//ff:what tanglPackage — a directory of TANGL documents read as one package
package registry

import "github.com/park-jun-woo/tangl/pkg/diag"

// tanglPackage is a directory read as one TANGL package: Dir is the directory
// as reported (as given, or the referencing package's Dir joined with the See
// path), Abs its absolute path (the package identity), Docs the documents
// that were read, Diags the problems of the documents that could not be read
// (their parse diagnostics, or TGV-032), and Err the error when the directory
// itself could not be read.
type tanglPackage struct {
	Dir   string
	Abs   string
	Docs  []*packageDoc
	Diags diag.List
	Err   error
}

//ff:func feature=cli type=command control=sequence
//ff:what checkDocument — the single-document check of one .md or .geul file, returning the document it read with its diagnostics
package tanglcli

import (
	"fmt"
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
	"github.com/park-jun-woo/tangl/pkg/validate"
)

// checkDocument checks the document file at path as a package of one
// document. A path that is neither .md nor .geul is an error. The document is
// read by registry.ReadDocument (a .md parsed in the locale of its headers, a
// .geul through tangeul.Load with its tiling verified); one that cannot be
// read gives its diagnostics (TGP, or TGV-032) and a nil document. A read
// document gives validate.Diagnose (TGV errors, then TGL warnings) and, when
// that holds no error, the gen.CheckFuncs diagnostics (funcsErrs) after them;
// the document is returned too, so tangl gen generates the one it checked.
func checkDocument(path string) (*ast.Document, diag.List, error) {
	if ext := filepath.Ext(path); ext != ".md" && ext != ".geul" {
		return nil, nil, fmt.Errorf("%s: not a TANGL document file; tangl check and tangl gen take a .md, a .geul or a directory", path)
	}
	d, diags := registry.ReadDocument(path)
	if d == nil {
		return nil, diags, nil
	}
	diags = validate.Diagnose(d)
	return d, append(diags, funcsErrs(diags, []*ast.Document{d})...), nil
}

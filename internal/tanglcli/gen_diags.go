//ff:func feature=cli type=command control=selection
//ff:what genDiags — the check tangl gen runs before generating: the package checks of a directory, a .md's package, or a .geul file
package tanglcli

import (
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
)

// genDiags runs the check that gates generation, with the Funcs check: a
// directory gets checkDir (every package under it), a .md file the package
// check of its directory (the package it is generated with — tango works by
// package), anything else checkDocument (a .geul, the one document the
// former `tangl gen <file.geul>` took, returned as doc for generation; another
// extension is its error). doc is nil but for a .geul.
func genDiags(path string, isDir bool) (doc *ast.Document, diags diag.List, err error) {
	switch {
	case isDir:
		return nil, checkDir(path), nil
	case filepath.Ext(path) == ".md":
		docs, ds := registry.CheckPackage(filepath.Dir(path))
		return nil, append(ds, funcsErrs(ds, docs)...), nil
	default:
		return checkDocument(path)
	}
}

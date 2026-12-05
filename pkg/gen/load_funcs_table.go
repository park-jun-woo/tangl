//ff:func feature=tangl type=analyzer control=sequence
//ff:what loadFuncsTable — resolves an alias to its Go package and reads its Funcs registry from source
package gen

import (
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// loadFuncsTable resolves a "using" alias to its Go import path the same way
// gen imports a Go-package alias (resolveAliasImport), locates the package from the
// document's directory and reads its Funcs variable. It returns nil (skip the
// alias) when the package cannot be located or parsed, or when Funcs exists
// but is not a readable map literal; a package without Funcs yields a table
// with Declared false.
func loadFuncsTable(doc *ast.Document, alias string) *funcsTable {
	spec := resolveAliasImport(doc, alias, nil)
	files := parsePackageFiles(filepath.Dir(doc.Path), spec.Path)
	if files == nil {
		return nil
	}
	value, declared := findFuncsVar(files)
	if !declared {
		return &funcsTable{ImportPath: spec.Path}
	}
	entries, ok := readFuncsEntries(value, files)
	if !ok {
		return nil
	}
	return &funcsTable{ImportPath: spec.Path, Declared: true, Entries: entries}
}

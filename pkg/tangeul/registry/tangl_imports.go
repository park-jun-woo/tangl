//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TanglImports — the Go import paths of the See aliases of a document that name TANGL packages, for gen
package registry

import (
	"fmt"
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TanglImports resolves the See references of doc (its Path locates it)
// and returns, keyed by alias, the Go import path of every one whose path
// names a TANGL package (a directory of TANGL documents relative to doc's
// directory; such a local package wins over a Go package of the same path):
// the module path of the nearest go.mod at or above that directory joined
// with the directory below the module root (goImportPath). A See naming a Go
// package is left out — gen imports its path as written. This is what
// gen.GenerateOptions.Imports takes. The error is a referenced directory that
// cannot be read or has no enclosing Go module.
func TanglImports(doc *ast.Document) (map[string]string, error) {
	dir, err := filepath.Abs(filepath.Dir(doc.Path))
	if err != nil {
		return nil, err
	}
	imports := make(map[string]string)
	for _, s := range doc.Sees {
		target := filepath.Join(dir, s.Package)
		isTangl, err := isTanglPackageDir(target)
		if !isTangl {
			continue
		}
		path := ""
		if err == nil {
			path, err = goImportPath(target)
		}
		if err != nil {
			return nil, fmt.Errorf("registry: %s: see %q: %w", doc.Path, s.Alias, err)
		}
		imports[s.Alias] = path
	}
	return imports, nil
}

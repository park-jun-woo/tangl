//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what generateOptions — each document's gen options: the loaders and its TANGL-package imports from the registry
package tango

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/gen"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
)

// generateOptions returns, per document of docs, the gen.GenerateOptions
// GeneratePackage takes: opts.Loaders, and as Imports the Go import paths of
// the document's See aliases that name TANGL packages, as
// registry.TanglImports resolves them (tango resolves no path itself). The
// error is the first document's whose references cannot be resolved.
func generateOptions(docs []*ast.Document, opts Options) ([]gen.GenerateOptions, error) {
	out := make([]gen.GenerateOptions, len(docs))
	for i, d := range docs {
		imports, err := registry.TanglImports(d)
		if err != nil {
			return nil, err
		}
		out[i] = gen.GenerateOptions{Loaders: opts.Loaders, Imports: imports}
	}
	return out, nil
}

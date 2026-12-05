//ff:type feature=tangl type=model
//ff:what GenerateOptions — file-definition loaders and the resolved TANGL-package imports used at generation time
package gen

import "github.com/park-jun-woo/tangl/pkg/materialize"

// GenerateOptions supplies what generation needs from outside the document:
// Loaders resolves file definitions; Imports maps every See alias that names
// a TANGL package to the Go import path of that package's generated code, as
// registry.TanglImports resolves it (the registry alone decides a See path's
// kind and resolves TANGL package paths). A See alias not in Imports is a Go
// package, imported by its path as written (resolveSeePath).
type GenerateOptions struct {
	Loaders materialize.DefinitionLoaderRegistry
	Imports map[string]string
}

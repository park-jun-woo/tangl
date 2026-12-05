//ff:type feature=tangl type=model
//ff:what CompileOptions — predicate Resolver and file-definition loaders for CompileDocument
package eval

import "github.com/park-jun-woo/tangl/pkg/materialize"

// CompileOptions supplies host predicate resolution and file-definition loaders.
type CompileOptions struct {
	Resolver Resolver
	Loaders  materialize.DefinitionLoaderRegistry
}

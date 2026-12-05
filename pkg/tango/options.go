//ff:type feature=tangl type=model
//ff:what Options — what Translate needs from outside the documents: the file-definition loaders
package tango

import "github.com/park-jun-woo/tangl/pkg/materialize"

// Options tunes Translate. The zero value is valid.
type Options struct {
	// Loaders resolves file-backed definitions at generation time
	// (gen.GenerateOptions.Loaders); nil loads none.
	Loaders materialize.DefinitionLoaderRegistry
}

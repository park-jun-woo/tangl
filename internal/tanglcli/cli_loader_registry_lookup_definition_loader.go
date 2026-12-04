//ff:func feature=cli type=model control=sequence
//ff:what cliLoaderRegistry.LookupDefinitionLoader — look up a built-in loader by type name
package tanglcli

import "github.com/park-jun-woo/tangl/pkg/materialize"

// LookupDefinitionLoader returns the built-in loader registered for typeName.
func (r cliLoaderRegistry) LookupDefinitionLoader(typeName string) (materialize.DefinitionLoader, bool) {
	l, ok := r[typeName]
	return l, ok
}

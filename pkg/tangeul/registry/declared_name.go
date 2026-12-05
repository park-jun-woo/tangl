//ff:type feature=tangl type=model
//ff:what declaredName — one case, definition or rule name a document declares, with its kind and line
package registry

// declaredName is one name a document declares in a package-wide namespace:
// Kind is "case", "definition", "rule" or "endpoint", Line the declaration's line.
type declaredName struct {
	Kind string
	Name string
	Line int
}

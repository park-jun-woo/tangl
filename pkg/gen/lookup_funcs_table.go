//ff:func feature=tangl type=analyzer control=sequence
//ff:what lookupFuncsTable — returns the alias's Funcs table, loading it once per CheckFuncs call
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// lookupFuncsTable returns the Funcs table of the package alias resolves to,
// reading it on first use and caching the result (nil = skip the alias).
func lookupFuncsTable(doc *ast.Document, alias string, cache map[string]*funcsTable) *funcsTable {
	if t, ok := cache[alias]; ok {
		return t
	}
	t := loadFuncsTable(doc, alias)
	cache[alias] = t
	return t
}

//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what needsCtxArg — reports whether any do argument holds a ctx reference inside an object/array value

//go:build ignore

package gen

import (
	"slices"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// needsCtxArg reports whether any do statement of a provides or internal body
// has an argument whose object/array value holds a ctx reference
// (hasNestedCtxRef), i.e. whether the generated file needs tanglCtxArg.
func needsCtxArg(doc *ast.Document) bool {
	var execs []ast.Exec
	for _, ep := range doc.Provides {
		execs = append(execs, ep.Execs...)
	}
	for _, in := range doc.Internals {
		execs = append(execs, in.Execs...)
	}
	for _, e := range execs {
		if slices.ContainsFunc(e.Args, hasNestedCtxRef) {
			return true
		}
	}
	return false
}

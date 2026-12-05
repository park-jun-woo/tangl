//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what needsTangl — reports whether the generated file calls the tangl runtime
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// needsTangl reports whether any generated code will call the tangl
// runtime: an endpoint's is-required declarations become tangl.Required
// checks, and a "once" do in a provides or internal body needs the
// tangl.OnceDone/OnceMark guard. Nothing else calls it (cases only judge).
func needsTangl(doc *ast.Document) bool {
	for _, ep := range doc.Provides {
		if len(ep.Requires) > 0 || hasOnce(ep.Execs) {
			return true
		}
	}
	for _, in := range doc.Internals {
		if hasOnce(in.Execs) {
			return true
		}
	}
	return false
}

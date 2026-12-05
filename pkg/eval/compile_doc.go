//ff:func feature=tangl type=engine control=sequence
//ff:what CompileDoc — compiles every doc rule with document-local-first resolution
package eval

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// CompileDoc compiles every tangl:Rules entry of doc into a rule-func closure.
// A bare (alias-less) host function name resolves to a sibling document rule
// first, else to res.Predicate.
func CompileDoc(doc *ast.Document, res Resolver) (map[string]func(toulmin.Context, toulmin.Specs) (float64, any), error) {
	return CompileDocument(doc, CompileOptions{Resolver: res})
}

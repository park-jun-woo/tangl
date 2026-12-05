//ff:func feature=tangl type=engine control=sequence
//ff:what Compile — binds one InlineRule host declaration into a rule-func closure
package eval

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// Compile binds a single InlineRule host declaration into a closure with
// the toulmin.RuleMeta.Fn signature. The host function is bound to res at
// compile time; an unresolved reference is returned as an error and never becomes a
// runtime lookup.
func Compile(r ast.InlineRule, res Resolver) (func(toulmin.Context, toulmin.Specs) (float64, any), error) {
	ef, err := compileRule(r, res)
	if err != nil {
		return nil, err
	}
	return func(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
		return ef(newScope(ctx, specs))
	}, nil
}

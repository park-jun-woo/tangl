//ff:func feature=tangl type=validator control=sequence
//ff:what ruleCallAliases — the package aliases a tangl:Rules entry calls through: its uses function and its condition's host calls
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// ruleCallAliases returns, in order, the alias of r's `uses` function and the
// alias of every host Call in r's condition — predicate-position Calls and
// value-position Calls (Compare operands, an Exists source) — skipping
// unqualified references. The walk is the one ruleCallAliasErrs does.
func ruleCallAliases(r ast.InlineRule) []string {
	var aliases []string
	add := func(fn ast.Ref) {
		if fn.Alias != "" {
			aliases = append(aliases, fn.Alias)
		}
	}
	if r.Using != nil {
		add(*r.Using)
	}
	addOperand := func(o ast.Operand) {
		walkOperand(o, func(op ast.Operand) {
			if c, ok := op.(ast.Call); ok {
				add(c.Fn)
			}
		})
	}
	walkExpr(r.Cond, func(e ast.Expr) {
		switch v := e.(type) {
		case ast.Call:
			add(v.Fn)
		case ast.Compare:
			addOperand(v.Lhs)
			addOperand(v.Rhs)
		case ast.Exists:
			addOperand(v.Source)
		}
	})
	return aliases
}

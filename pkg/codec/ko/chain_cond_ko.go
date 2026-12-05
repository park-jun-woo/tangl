//ff:func feature=tangl type=parser control=sequence
//ff:what chainCondKo — chain a condition term onto the running expression with and/or
package ko

import "github.com/park-jun-woo/tangl/pkg/ast"

// chainCondKo returns term as the seed of a condition list (result nil) or
// result op term as an ast.Logic.
func chainCondKo(result ast.Expr, op string, term ast.Expr) ast.Expr {
	if result == nil {
		return term
	}
	return ast.Logic{Op: op, Terms: []ast.Expr{result, term}}
}

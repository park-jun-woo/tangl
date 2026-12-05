//ff:func feature=tangl type=codegen control=sequence
//ff:what nodeUsing — the using function a case node registers (its own, or its tangl:Rules entry's), nil for none
package gen

import (
	"slices"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// nodeUsing returns the using function Ref case node n registers, mirroring
// nodeFn's resolution order: the node's own using Ref; none when a checking
// clause resolves the node (an alias-qualified target, or a case of this
// document); otherwise the using Ref of the same-named tangl:Rules entry, or
// nil (the node calls a same-package function of its own name).
func nodeUsing(gc *genContext, n ast.Node) *ast.Ref {
	if n.Using != nil {
		return n.Using
	}
	if n.Checking != nil {
		if n.Checking.Alias != "" || slices.ContainsFunc(gc.Doc.Cases, func(c ast.Case) bool { return c.Name == n.Checking.Name }) {
			return nil
		}
	}
	if rule, ok := gc.Rules[n.Name]; ok && rule.Using != nil {
		return rule.Using
	}
	return nil
}

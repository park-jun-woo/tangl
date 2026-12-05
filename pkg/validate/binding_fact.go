//ff:type feature=tangl type=model
//ff:what bindingFact — one case node and whether a same-name rule declaration exists, as the binding rule graph sees it
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// bindingFact is a case node and whether tangl:Rules declares a rule of the
// same name.
type bindingFact struct {
	Node     ast.Node
	Declared bool
}

//ff:func feature=tangl type=parser control=selection
//ff:what doCondKo — render a do statement's condition (a bare 면, a negated 이/가 아니면, or a 확신 gate)
package ko

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// doCondKo renders the condition that follows the condition name in a do
// statement: the bare 받침-selected 면/이면, the negated 이/가 아니면 (받침-selected)
// when Unless is set, or the 확신 gate (which replaces the 면). A negated
// condition with a 확신 gate has no surface form and is an error.
func doCondKo(e ast.Exec) (string, error) {
	switch {
	case e.Unless && e.Certainty != nil:
		return "", fmt.Errorf("ko: do statement %q 아니면 carries a certainty gate, which a negated condition does not take", e.Node)
	case e.Unless:
		return josaFor(e.Node, "이", "가") + " 아니면", nil
	case e.Certainty == nil:
		return josaFor(e.Node, "이면", "면"), nil
	default:
		return renderCertaintyKo(*e.Certainty)
	}
}

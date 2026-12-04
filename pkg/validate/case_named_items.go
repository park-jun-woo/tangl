//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what caseNamedItems — a case's name, required fields, nodes and their references as namedItems
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// caseNamedItems returns c's name, required fields, every node name with its
// using / checking references, with terms and grounds, and every do / undo
// function reference as namedItems.
func caseNamedItems(c ast.Case) []namedItem {
	out := []namedItem{{"case name", c.Name, c.Line}}
	out = append(out, requireNamedItems(c.Requires)...)
	for _, n := range c.Nodes {
		out = append(out, namedItem{"node name", n.Name, n.Line})
		out = append(out, refNamedItems("function reference", n.Using, n.Line)...)
		out = append(out, refNamedItems("checking reference", n.Checking, n.Line)...)
		out = append(out, termsNamedItems("with term", n.With, n.Line)...)
		out = append(out, termsNamedItems("grounds name", n.Grounds, n.Line)...)
	}
	for _, e := range c.Execs {
		out = append(out, refNamedItems("function reference", e.Func, e.Line)...)
	}
	return out
}

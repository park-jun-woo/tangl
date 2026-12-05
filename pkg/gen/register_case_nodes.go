//ff:func feature=tangl type=codegen control=iteration dimension=2
//ff:what registerCaseNodes — writes one rule registration statement per case node
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// registerCaseNodes writes one g.Rule/Counter/Except(...) registration
// statement per case node, in document order, chaining
// With/Qualifier/Grounds/Level clauses — one With per definition term, then one
// With(toulmin.InSpec{…}) per `{…}` rule argument (ruleArgs; doInSpecExpr — a
// top-level ctx reference is a Path toulmin reads at evaluation time, nested
// ctx references were rejected by checkRuleArgs) — and returns the node name
// -> Go variable map later steps use to attach defeat and supersede edges.
func registerCaseNodes(w *strings.Builder, gc *genContext, c ast.Case) map[string]nodeInfo {
	nodes := make(map[string]nodeInfo, len(c.Nodes))
	for _, n := range c.Nodes {
		v := goIdent(n.Name)
		fmt.Fprintf(w, "\t%s := g.%s(%s)", v, roleMethod(n.Role), nodeFn(gc, n))
		with := n.With
		grounds := n.Grounds
		if rule, ok := gc.Rules[n.Name]; ok {
			with = appendUniqueStrings(with, rule.With...)
			with = appendUniqueStrings(with, ast.RuleSpecNames(rule)...)
			grounds = appendUniqueStrings(grounds, rule.Grounds...)
		}
		for _, term := range with {
			fmt.Fprintf(w, ".With(%s)", withArg(gc, term))
		}
		for _, a := range ruleArgs(gc, n) {
			fmt.Fprintf(w, ".With(%s)", doInSpecExpr(a, ""))
		}
		if n.Qualified != nil {
			fmt.Fprintf(w, ".Qualifier(%s)", formatFloat(*n.Qualified))
		}
		if len(grounds) > 0 {
			fmt.Fprintf(w, ".Grounds(%s)", groundsArg(grounds))
		}
		if n.Level != ast.LevelUnset {
			fmt.Fprintf(w, ".Level(%s)", levelArg(n.Level))
		}
		fmt.Fprintln(w)
		nodes[n.Name] = nodeInfo{Var: v, Node: n}
	}
	return nodes
}

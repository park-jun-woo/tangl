//ff:func feature=tangl type=validator control=iteration dimension=3
//ff:what checkWithRefs — verifies with-clause terms name an existing Definitions entry
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// checkWithRefs verifies the with terms of every rule and (legacy) case
// node: a term written in a with clause must be defined (undefinedTermGraph —
// a term only inferred from a rule's spec operand may be undefined, TGV-013),
// and a rule's defined term must produce a Spec (specCapable, TGV-014).
func checkWithRefs(doc *ast.Document) []error {
	defs := defNameSet(doc)
	defByName := make(map[string]ast.Definition, len(doc.Defs))
	for _, d := range doc.Defs {
		defByName[d.Name] = d
	}
	var errs []error
	for _, rule := range doc.Rules {
		explicit := make(map[string]bool, len(rule.With))
		for _, term := range rule.With {
			explicit[term] = true
		}
		terms := append(append([]string(nil), rule.With...), ast.RuleSpecNames(rule)...)
		seen := map[string]bool{}
		for _, term := range terms {
			if seen[term] {
				continue
			}
			seen[term] = true
			if violates(undefinedTermGraph(), termFact{Defined: defs[term], Explicit: explicit[term]}) {
				errs = append(errs, errAt(doc.Path, rule.Line, diag.CodeUndefinedTerm, "rule %q references undefined definition %q", rule.Name, term))
			} else if defs[term] && !specCapable(defByName[term]) {
				errs = append(errs, errAt(doc.Path, rule.Line, diag.CodeTermNotSpec, "rule %q references definition %q that cannot produce a Spec", rule.Name, term))
			}
		}
	}
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			for _, term := range n.With {
				if violates(undefinedTermGraph(), termFact{Defined: defs[term], Explicit: true}) {
					errs = append(errs, errAt(doc.Path, n.Line, diag.CodeUndefinedTerm, "case %q: node %q references undefined term %q", c.Name, n.Name, term))
				}
			}
		}
	}
	return errs
}

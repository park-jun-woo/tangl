//ff:func feature=tangl type=validator control=sequence
//ff:what undefinedTermGraph — TGV-013 as a toulmin graph: an undefined with term, except an inferred one
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// undefinedTermGraph declares the undefined-term rule (DIAGNOSTICS.ko.md
// TGV-013): termUndefined claims a violation and termInferred defeats it.
func undefinedTermGraph() *toulmin.Graph {
	g := toulmin.NewGraph("tangl:validate:undefined-term")
	undefined := g.Rule(termUndefined)
	g.Except(termInferred).Attacks(undefined)
	return g
}

//ff:func feature=tangl type=validator control=iteration dimension=2
//ff:what checkEndpointExecs — provides-body statement checks (no run/check; do only; unless takes no certainty gate)
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// checkEndpointExecs verifies the statements of every provides body: run/check
// statements are not accepted (a case is judged by naming it in a do
// statement's condition), every execution statement must be a do statement
// (undo and run are not accepted there), and a negated condition (unless)
// takes no certainty gate.
func checkEndpointExecs(doc *ast.Document) []error {
	var errs []error
	for _, ep := range doc.Provides {
		if len(ep.Runs) > 0 || len(ep.Checks) > 0 {
			errs = append(errs, errAt(doc.Path, ep.Line, "provides %q: run/check statements are not accepted in a provides body; name the case in a do statement's condition", ep.Name))
		}
		for _, e := range ep.Execs {
			if e.Kind != ast.DoExec {
				errs = append(errs, errAt(doc.Path, e.Line, "provides %q: %s statements are not accepted in a provides body", ep.Name, execWord(e.Kind)))
			}
			if e.Unless && e.Certainty != nil {
				errs = append(errs, errAt(doc.Path, e.Line, "provides %q: do unless `%s` carries a certainty gate, which unless does not take", ep.Name, e.Node))
			}
		}
	}
	return errs
}

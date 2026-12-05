//ff:func feature=tangl type=validator control=iteration dimension=2
//ff:what checkEndpointCaseRefs — verifies provides run/check targets and do condition cases name existing cases
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// checkEndpointCaseRefs verifies that every `run`/`check` case and every do
// statement's condition case named by a tangl:Provides endpoint exists in the
// document.
func checkEndpointCaseRefs(doc *ast.Document) []error {
	cases := caseNameSet(doc)
	var errs []error
	for _, ep := range doc.Provides {
		for _, name := range ep.Runs {
			if !cases[name] {
				errs = append(errs, errAt(doc.Path, ep.Line, "provides %q: run case %q does not exist", ep.Name, name))
			}
		}
		for _, name := range ep.Checks {
			if !cases[name] {
				errs = append(errs, errAt(doc.Path, ep.Line, "provides %q: check case %q does not exist", ep.Name, name))
			}
		}
		for _, e := range ep.Execs {
			if !cases[e.Node] {
				errs = append(errs, errAt(doc.Path, e.Line, "provides %q: do condition case %q does not exist", ep.Name, e.Node))
			}
		}
	}
	return errs
}

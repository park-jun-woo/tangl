//ff:func feature=tangl type=validator control=iteration dimension=2 pattern=error-collection
//ff:what caseNodeFuncErrs — checks each case node's aliased using function is a rule listed in Funcs
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// caseNodeFuncErrs checks every case node whose using function is
// alias-qualified (a checking node names a case, not a function, and is
// skipped): the function must be listed in Funcs and be a rule.
func caseNodeFuncErrs(doc *ast.Document, cache map[string]*funcsTable) []error {
	var errs []error
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Using == nil || n.Using.Alias == "" || n.Checking != nil {
				continue
			}
			site := funcSite{Line: n.Line, Label: "rule", Role: "a case node", Ref: n.Using, Want: funcKindRule}
			errs = append(errs, funcSiteErrs(doc.Path, site, lookupFuncsTable(doc, n.Using.Alias, cache))...)
		}
	}
	return errs
}

//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what ruleNamedItems — Rules entries with their uses / with / grounds names as namedItems
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// ruleNamedItems returns every tangl:Rules entry name with its `uses`
// reference, `with` terms and grounds as namedItems.
func ruleNamedItems(rules []ast.InlineRule) []namedItem {
	var out []namedItem
	for _, r := range rules {
		out = append(out, namedItem{"Rules entry", r.Name, orStmt(r.NameSpan, ruleAt(r))})
		out = append(out, refNamedItems("function reference", r.Using, ruleAt(r))...)
		out = append(out, termsNamedItems("with term", r.With, ruleAt(r))...)
		out = append(out, termsNamedItems("grounds name", r.Grounds, ruleAt(r))...)
	}
	return out
}

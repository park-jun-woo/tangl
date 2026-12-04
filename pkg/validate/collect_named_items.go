//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what collectNamedItems — every name written in a document, in section order
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// collectNamedItems gathers every name a document writes — declarations
// (Subject, See, Definitions and fields, Rules, cases, nodes, required
// fields, endpoints) and function / term references (using, checking, do /
// undo, `as` SpecRefs, with, grounds) — in section order.
func collectNamedItems(doc *ast.Document) []namedItem {
	items := []namedItem{{Kind: "Subject", Name: doc.Subject}}
	for _, s := range doc.Sees {
		items = append(items, namedItem{"See alias", s.Alias, s.Line}, namedItem{"See package", s.Package, s.Line})
	}
	items = append(items, defNamedItems(doc.Defs)...)
	items = append(items, ruleNamedItems(doc.Rules)...)
	for _, c := range doc.Cases {
		items = append(items, caseNamedItems(c)...)
	}
	for _, ep := range doc.Provides {
		items = append(items, namedItem{"Endpoint name", ep.Name, ep.Line})
		items = append(items, requireNamedItems(ep.Requires)...)
	}
	return items
}

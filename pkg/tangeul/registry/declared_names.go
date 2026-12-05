//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what declaredNames — every case, definition, rule and endpoint name a document declares, in document order
package registry

import "github.com/park-jun-woo/tangl/pkg/ast"

// declaredNames lists the definition, rule, case and endpoint names d
// declares, in the order of their sections.
func declaredNames(d *ast.Document) []declaredName {
	var out []declaredName
	for _, def := range d.Defs {
		out = append(out, declaredName{Kind: "definition", Name: def.Name, Line: def.Line})
	}
	for _, r := range d.Rules {
		out = append(out, declaredName{Kind: "rule", Name: r.Name, Line: r.Line})
	}
	for _, c := range d.Cases {
		out = append(out, declaredName{Kind: "case", Name: c.Name, Line: c.Line})
	}
	for _, ep := range d.Provides {
		out = append(out, declaredName{Kind: "endpoint", Name: ep.Name, Line: ep.Line})
	}
	return out
}

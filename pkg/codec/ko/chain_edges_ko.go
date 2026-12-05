//ff:func feature=tangl type=parser control=iteration dimension=2
//ff:what chainEdgesKo — desugar a supersede chain into every earlier→later edge
package ko

import "github.com/park-jun-woo/tangl/pkg/ast"

// chainEdgesKo desugars a supersede chain (left = higher priority) into every
// earlier→later pair; the first edge keeps the chain's names for the codec
// round trip.
func chainEdgesKo(names []string, line int) []ast.Supersede {
	edges := make([]ast.Supersede, 0, len(names)*(len(names)-1)/2)
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			edges = append(edges, ast.Supersede{Superseder: names[i], Superseded: names[j], Line: line})
		}
	}
	edges[0].Chain = append([]string(nil), names...)
	return edges
}

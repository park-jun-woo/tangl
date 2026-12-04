//ff:func feature=tangl type=validator control=iteration dimension=2
//ff:what TestImportNames — importNames covers every import name gen binds, across feature-rich documents
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/gen"
	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestImportNames checks that validate's importNames is a superset of
// gen.ImportNames for documents exercising every gated import (compare
// operators, paths, any/exists, every ticks, once/undo, See aliases).
func TestImportNames(t *testing.T) {
	for _, path := range []string{"../parser/testdata/transfer.md", "../parser/testdata/rules_expr.md", "../parser/testdata/grounded.md", "../parser/testdata/supersede_level.md", "../../test/factory-line-cascade.md", "../../test/newsletter-tick-fixed.md"} {
		doc, err := parser.Parse(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		have := make(map[string]bool)
		for _, n := range importNames(doc) {
			have[n] = true
		}
		for _, n := range gen.ImportNames(doc) {
			if !have[n] {
				t.Errorf("%s: gen imports %q, importNames misses it", path, n)
			}
		}
	}
}

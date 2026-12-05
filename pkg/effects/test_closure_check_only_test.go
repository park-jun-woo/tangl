//ff:func feature=tangl type=analyzer control=sequence
//ff:what TestClosureCheckOnly — a check-only endpoint always yields an empty closure
package effects

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestClosureCheckOnly verifies that an endpoint with only a `check` clause
// (Evaluate mode, no execution) always yields an empty effect summary, even
// though the checked case has a `do` edge. Provides bodies no longer accept
// check and cases no longer accept do, so the document is built by hand in
// the previous form Closure still walks.
func TestClosureCheckOnly(t *testing.T) {
	doc := &ast.Document{
		Cases: []ast.Case{{Name: "x", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "f", Name: "act"}, Node: "a"},
		}}},
		Provides: []ast.Endpoint{{Name: "peek", Checks: []string{"x"}}},
	}
	entries, err := Closure(doc, "peek")
	if err != nil {
		t.Fatalf("Closure: %v", err)
	}
	if entries == nil || len(entries) != 0 {
		t.Errorf("Closure(peek) = %+v, want empty slice", entries)
	}
}

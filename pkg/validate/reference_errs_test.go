//ff:func feature=tangl type=validator control=sequence
//ff:what TestReferenceErrs — collects dangling references but not cycles or host-call aliases
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestReferenceErrs(t *testing.T) {
	doc := &ast.Document{
		Path:  "d.md",
		Rules: []ast.InlineRule{{Name: "r", Cond: ast.Call{Fn: ast.Ref{Alias: "q", Name: "f"}}}},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a"}}, Attacks: []ast.Attack{{Attacker: "a", Target: "a", Line: 2}}}},
	}
	if errs := referenceErrs(doc, nil); len(errs) != 0 {
		t.Fatalf("self-attack and host-call alias are not reference errors: %v", errs)
	}
	doc.Cases[0].Attacks[0].Target = "ghost"
	if errs := referenceErrs(doc, nil); len(errs) != 1 {
		t.Fatalf("want 1 error, got %v", errs)
	}
}

//ff:func feature=tangl type=util control=sequence
//ff:what TestCaseOwner — the first document declaring a case name, nil when none does
package registry

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCaseOwner(t *testing.T) {
	a := &packageDoc{Path: "a.md", AST: &ast.Document{Cases: []ast.Case{{Name: "x"}}}}
	b := &packageDoc{Path: "b.md", AST: &ast.Document{Cases: []ast.Case{{Name: "y"}, {Name: "z"}}}}
	p := &tanglPackage{Docs: []*packageDoc{a, b}}
	if got := caseOwner(p, "z"); got != b {
		t.Fatalf("caseOwner(z) = %v, want b", got)
	}
	if got := caseOwner(p, "none"); got != nil {
		t.Fatalf("caseOwner(none) = %v, want nil", got)
	}
}

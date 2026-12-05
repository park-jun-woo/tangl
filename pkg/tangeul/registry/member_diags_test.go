//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestMemberDiags — an unreadable referenced package is TGV-032 and a document's own check runs as a package member
package registry

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestMemberDiags(t *testing.T) {
	bad := &tanglPackage{Dir: "bad", Err: errors.New("denied")}
	a := &packageDoc{Path: "app/a.md", Tangl: map[string]*tanglPackage{"bad": bad}, AST: &ast.Document{
		Package: "app", Subject: "a",
		Sees:  []ast.See{{Alias: "bad", Package: "../bad", Line: 4}},
		Cases: []ast.Case{{Name: "x", Line: 7, Nodes: []ast.Node{{Name: "n", Line: 8, Checking: &ast.Ref{Name: "y"}}}}},
	}}
	b := &packageDoc{Path: "app/b.md", Tangl: map[string]*tanglPackage{}, AST: &ast.Document{
		Package: "app", Subject: "b",
		Cases: []ast.Case{{Name: "y", Line: 3, Nodes: []ast.Node{{Name: "m", Line: 4}}}},
	}}
	out := memberDiags(&tanglPackage{Dir: "app", Docs: []*packageDoc{a, b}})
	if len(out) == 0 || out[0].Code != diag.CodePackageLoad || out[0].Pos.Line != 4 {
		t.Fatalf("diags = %v", out)
	}
	for _, d := range out {
		if d.Code == diag.CodeMissingCase {
			t.Errorf("a case of a sibling document must resolve: %v", d)
		}
	}
}

//ff:func feature=tangl type=validator control=sequence
//ff:what TestDuplicateNameDiags — a name of one kind declared by two documents is TGV-030; a repeat inside one document or another kind is not
package registry

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestDuplicateNameDiags(t *testing.T) {
	p := &tanglPackage{Docs: []*packageDoc{
		{Path: "app/a.md", AST: &ast.Document{Cases: []ast.Case{{Name: "x", Line: 3}, {Name: "x", Line: 4}}}},
		{Path: "app/b.md", AST: &ast.Document{
			Defs:  []ast.Definition{{Name: "x", Line: 2}},
			Cases: []ast.Case{{Name: "x", Line: 7}},
		}},
	}}
	out := duplicateNameDiags(p)
	if len(out) != 1 || out[0].Code != diag.CodePackageDuplicate || out[0].Path != "app/b.md" || out[0].Pos.Line != 7 {
		t.Fatalf("diags = %v", out)
	}
}

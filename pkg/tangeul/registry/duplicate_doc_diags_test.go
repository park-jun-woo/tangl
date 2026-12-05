//ff:func feature=tangl type=validator control=sequence
//ff:what TestDuplicateDocDiags — a document name declared again in the same package is TGV-031 at the later document
package registry

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestDuplicateDocDiags(t *testing.T) {
	p := &tanglPackage{Docs: []*packageDoc{
		{Path: "app/a.md", AST: &ast.Document{Subject: "order"}},
		{Path: "app/b.md", AST: &ast.Document{Subject: "pay"}},
		{Path: "app/c.md", AST: &ast.Document{Subject: "order"}},
	}}
	out := duplicateDocDiags(p)
	if len(out) != 1 || out[0].Code != diag.CodeDocumentDuplicate || out[0].Path != "app/c.md" {
		t.Fatalf("diags = %v", out)
	}
}

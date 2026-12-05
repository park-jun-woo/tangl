//ff:func feature=tangl type=validator control=sequence
//ff:what TestCrossDocCycleDiags — a cycle across packages touching the checked one is reported, a one-document cycle is not
package registry

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCrossDocCycleDiags(t *testing.T) {
	root := &tanglPackage{Dir: "app", Abs: "/x/app"}
	lib := &tanglPackage{Dir: "lib", Abs: "/x/lib"}
	a := &packageDoc{Path: "app/a.md", Tangl: map[string]*tanglPackage{"lib": lib}, AST: &ast.Document{Cases: []ast.Case{
		{Name: "ca", Line: 4, Nodes: []ast.Node{{Checking: &ast.Ref{Alias: "lib", Name: "cb"}}}},
		{Name: "self1", Line: 8, Nodes: []ast.Node{{Checking: &ast.Ref{Name: "self2"}}}},
		{Name: "self2", Line: 9, Nodes: []ast.Node{{Checking: &ast.Ref{Name: "self1"}}}},
	}}}
	b := &packageDoc{Path: "lib/b.md", Tangl: map[string]*tanglPackage{"app": root}, AST: &ast.Document{Cases: []ast.Case{
		{Name: "cb", Line: 2, Nodes: []ast.Node{{Checking: &ast.Ref{Alias: "app", Name: "ca"}}}},
	}}}
	root.Docs = []*packageDoc{a}
	lib.Docs = []*packageDoc{b}
	l := &packageLoader{pkgs: map[string]*tanglPackage{root.Abs: root, lib.Abs: lib}}
	out := crossDocCycleDiags(l, root)
	if len(out) != 1 || out[0].Pos.Line != 4 || !strings.Contains(out[0].Message, "app/a.md#ca") {
		t.Fatalf("diags = %v", out)
	}
}

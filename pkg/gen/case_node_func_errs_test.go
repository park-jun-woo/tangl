//ff:func feature=tangl type=validator control=sequence
//ff:what TestCaseNodeFuncErrs — skips unaliased, local and checking nodes; checks aliased using functions against Funcs
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCaseNodeFuncErrs(t *testing.T) {
	const p = "testdata/funcsmod/policy.md"
	doc := &ast.Document{
		Path: p,
		Sees: []ast.See{{Alias: "c", Package: "example.com/funcsmod/calls"}},
		Cases: []ast.Case{{Name: "ok", Nodes: []ast.Node{
			{Name: "plain", Line: 1},
			{Name: "local", Using: &ast.Ref{Name: "Respond"}, Line: 2},
			{Name: "checked", Using: &ast.Ref{Alias: "c", Name: "Respond"}, Checking: &ast.Ref{Name: "x"}, Line: 3},
			{Name: "allowed", Using: &ast.Ref{Alias: "c", Name: "Allow"}, Line: 4},
			{Name: "responds", Using: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 5},
		}}},
	}
	errs := caseNodeFuncErrs(doc, map[string]*funcsTable{})
	want := p + ":5: rule `c`.`Respond`: \"Respond\" in Funcs of package \"example.com/funcsmod/calls\" is a do function; a case node needs a rule function"
	if len(errs) != 1 || errs[0].Error() != want {
		t.Fatalf("got %v, want [%s]", errs, want)
	}
	if errs := caseNodeFuncErrs(&ast.Document{Path: p}, nil); errs != nil {
		t.Errorf("no cases: got %v", errs)
	}
}

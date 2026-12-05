//ff:func feature=tangl type=validator control=sequence
//ff:what TestDoCondAliasKindErrs — body do conditions are judged in document order; the package check reports them through checkAliasKinds
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestDoCondAliasKindErrs(t *testing.T) {
	f := &ast.Ref{Name: "f"}
	doc := &ast.Document{
		Path: "x.md",
		Sees: []ast.See{{Alias: "adm", Package: "./adm"}},
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: f, Node: "ok", NodeAlias: "adm", Line: 3},
			{Kind: ast.DoExec, Func: f, Node: "nope", NodeAlias: "adm", Line: 4},
		}}},
	}
	tanglCases := map[string]map[string]bool{"adm": {"ok": true}}
	if errs := doCondAliasKindErrs(doc, tanglCases); len(errs) != 1 {
		t.Fatalf("errs = %v", errs)
	}
	if errs := checkAliasKinds(doc, tanglCases); len(errs) != 1 {
		t.Fatalf("checkAliasKinds errs = %v", errs)
	}
}

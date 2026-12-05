//ff:func feature=tangl type=validator control=sequence
//ff:what TestFuncAliasKindErrs — a call through a TANGL-package alias is TGV-028, one through a Go-package alias is fine
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestFuncAliasKindErrs(t *testing.T) {
	doc := &ast.Document{Path: "a.md", Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{
		{Func: &ast.Ref{Alias: "adm", Name: "F"}, Line: 3},
		{Func: &ast.Ref{Alias: "log", Name: "F"}, Line: 4},
	}}}}
	errs := funcAliasKindErrs(doc, map[string]map[string]bool{"adm": {"x": true}})
	if len(errs) != 1 || errs[0].(diag.Diagnostic).Code != diag.CodeRefKind || errs[0].Error() != `a.md:3: provides "e" calls a function through "adm", which names a TANGL package, not a Go package` {
		t.Fatalf("got %v", errs)
	}
}

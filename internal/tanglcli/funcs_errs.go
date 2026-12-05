//ff:func feature=cli type=command control=iteration dimension=1
//ff:what funcsErrs — the gen.CheckFuncs errors of documents whose diagnostics hold no error
package tanglcli

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/park-jun-woo/tangl/pkg/gen"
)

// funcsErrs checks every document of docs against the Funcs registries of the
// packages it calls (gen.CheckFuncs) and returns its TGV-033…037 and TGV-040
// diagnostics in document order. Nothing is checked when diags holds an error: the Funcs check reads
// only valid documents.
func funcsErrs(diags diag.List, docs []*ast.Document) diag.List {
	if len(diags.Filter(diag.Error)) > 0 {
		return nil
	}
	var out diag.List
	for _, d := range docs {
		l, _ := diag.FromError(gen.CheckFuncs(d))
		out = append(out, l...)
	}
	return out
}

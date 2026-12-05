//ff:func feature=tangl type=validator control=iteration dimension=1 pattern=error-collection
//ff:what execFuncErrs — checks each aliased do statement against Funcs (kind do, in/out names)
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// execFuncErrs checks every alias-qualified do statement of one body: the
// function must be listed in Funcs, be a do, and accept the statement's
// argument and output names.
func execFuncErrs(doc *ast.Document, cache map[string]*funcsTable, execs []ast.Exec) []error {
	var errs []error
	for _, e := range execs {
		if e.Func == nil || e.Func.Alias == "" {
			continue
		}
		site := funcSite{Line: e.Line, Label: "do", Role: "a do statement", Ref: e.Func, Want: funcKindDo, Args: e.Args, Outputs: e.Outputs}
		errs = append(errs, funcSiteErrs(doc.Path, site, lookupFuncsTable(doc, e.Func.Alias, cache))...)
	}
	return errs
}

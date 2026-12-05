//ff:func feature=tangl type=validator control=iteration dimension=1 pattern=error-collection
//ff:what CheckFuncs — checks every alias-qualified call against the referenced package's Funcs registry
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// CheckFuncs reports every alias-qualified TANGL call that the referenced Go
// package does not list in its Funcs registry. It checks tangl:Rules entries
// and case nodes using an aliased function (the entry must be a rule and each
// `{…}` argument name an `in:` name of its Usage) and the do statements of
// provides and internal bodies (the entry must be a do, each argument name
// must be an `in:` name of its Usage — unless its `in:` is the wildcard "*"
// — and each output name an `out:` name).
// Packages are read statically from source; an alias whose package cannot be
// located, parsed or read is skipped. Unaliased (same-package) references
// are not checked. The violations come back as a diag.List of TGV-033…037
// error diagnostics (nil when there are none), in document order: rules,
// then case nodes, then provides, then internals.
func CheckFuncs(doc *ast.Document) error {
	cache := map[string]*funcsTable{}
	errs := inlineRuleFuncErrs(doc, cache)
	errs = append(errs, caseNodeFuncErrs(doc, cache)...)
	for _, ep := range doc.Provides {
		errs = append(errs, execFuncErrs(doc, cache, ep.Execs)...)
	}
	for _, in := range doc.Internals {
		errs = append(errs, execFuncErrs(doc, cache, in.Execs)...)
	}
	return errs.Err()
}

//ff:func feature=tangl type=validator control=sequence pattern=error-collection
//ff:what referenceErrs — every dangling-reference violation the .geul stream cannot encode
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// referenceErrs runs the reference checks whose violations the .geul stream
// cannot even write (it has no slot for an undeclared node, case or alias):
// don't / supersedes nodes, exec trigger nodes, run / checking / endpoint /
// Internal case targets, and the checking / using / do / undo / do
// condition package aliases.
func referenceErrs(doc *ast.Document, pkgCases map[string]bool) []error {
	errs := checkAttackRefs(doc)
	errs = append(errs, checkSupersedeRefs(doc)...)
	errs = append(errs, checkExecNodeRefs(doc)...)
	errs = append(errs, checkRunCaseRefs(doc)...)
	errs = append(errs, checkCheckingRefs(doc, pkgCases)...)
	errs = append(errs, checkCheckingAliasRefs(doc)...)
	errs = append(errs, checkDoCondAliasRefs(doc)...)
	errs = append(errs, checkEndpointCaseRefs(doc, pkgCases)...)
	errs = append(errs, checkInternalCaseRefs(doc, pkgCases)...)
	errs = append(errs, checkUsingAliasRefs(doc)...)
	return append(errs, checkExecFuncAliasRefs(doc)...)
}

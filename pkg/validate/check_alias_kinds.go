//ff:func feature=tangl type=validator control=sequence pattern=error-collection
//ff:what checkAliasKinds — the package-check alias rules: reference kind against use (TGV-028), qualified checking target and do condition (TGV-009)
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// checkAliasKinds runs the alias rules that need the kind of each See
// reference, which only the package check knows (tanglCases, see
// DiagnoseInPackage): every alias-qualified checking target
// (checkingAliasKindErrs), every alias-qualified body do condition
// (doCondAliasKindErrs), then every function called through a TANGL-package
// alias (funcAliasKindErrs). A nil tanglCases is a single-document check,
// which does not look at alias-qualified references, so it reports nothing.
func checkAliasKinds(doc *ast.Document, tanglCases map[string]map[string]bool) []error {
	if tanglCases == nil {
		return nil
	}
	errs := checkingAliasKindErrs(doc, tanglCases)
	errs = append(errs, doCondAliasKindErrs(doc, tanglCases)...)
	return append(errs, funcAliasKindErrs(doc, tanglCases)...)
}

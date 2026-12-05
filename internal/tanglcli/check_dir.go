//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkDir — the package check of every TANGL package under a directory, with the Funcs errors of the packages without errors
package tanglcli

import (
	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
)

// checkDir checks every TANGL package under root (registry.PackageDirs,
// root included, recursively; directories without TANGL documents are not
// packages): each gets registry.CheckPackage, and the documents of a package
// whose diagnostics hold no error get the gen.CheckFuncs check (funcsErrs).
func checkDir(root string) diag.List {
	var diags diag.List
	for _, dir := range registry.PackageDirs(root) {
		docs, ds := registry.CheckPackage(dir)
		diags = append(diags, ds...)
		diags = append(diags, funcsErrs(ds, docs)...)
	}
	return diags
}

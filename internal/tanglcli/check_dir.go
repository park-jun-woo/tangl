//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkDir — the package check of every TANGL package under a directory, its Sees of ignored packages, and the Funcs errors of the packages without errors
package tanglcli

import (
	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
)

// checkDir checks every TANGL package under root that the walk keeps
// (walkPackages: root included, recursively, .tgignore applied; directories
// without TANGL documents are not packages): each gets registry.CheckPackage
// and TGV-039 for a See naming a package the walk left out
// (ignoredSeeDiags), and the documents of a package whose diagnostics hold
// no error get the gen.CheckFuncs check (funcsErrs).
func checkDir(root string) diag.List {
	kept, excluded := walkPackages(root)
	out := make(map[string]bool, len(excluded))
	for _, d := range excluded {
		out[d] = true
	}
	var diags diag.List
	for _, dir := range kept {
		docs, ds := registry.CheckPackage(dir)
		ds = append(ds, ignoredSeeDiags(docs, out)...)
		diags = append(diags, ds...)
		diags = append(diags, funcsErrs(ds, docs)...)
	}
	return diags
}

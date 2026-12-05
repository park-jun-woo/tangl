//ff:func feature=tangl type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkPackages — the package check of every directory: the documents read and all the diagnostics
package tango

import (
	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
)

// checkPackages runs registry.CheckPackage on every directory of dirs, in
// order, and returns one tanglPackage per directory (no documents for one
// that cannot be read) and the diagnostics of all of them.
func checkPackages(dirs []string) ([]tanglPackage, diag.List) {
	pkgs := make([]tanglPackage, 0, len(dirs))
	var diags diag.List
	for _, dir := range dirs {
		docs, ds := registry.CheckPackage(dir)
		pkgs = append(pkgs, tanglPackage{Dir: dir, Docs: docs})
		diags = append(diags, ds...)
	}
	return pkgs, diags
}

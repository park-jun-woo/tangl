//ff:func feature=cli type=command control=sequence
//ff:what packageDirs — the TANGL package directories under root that tangl check and tangl gen walk (the one place to filter them)
package tanglcli

import "github.com/park-jun-woo/tangl/pkg/tangeul/registry"

// packageDirs returns every directory under root, root included, holding
// TANGL documents (registry.PackageDirs) — the one directory walk of
// `tangl check <dir>` and `tangl gen <dir>`, so a rule that leaves
// directories out (an ignore file) goes here alone.
func packageDirs(root string) []string {
	return registry.PackageDirs(root)
}

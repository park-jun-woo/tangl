//ff:func feature=cli type=command control=iteration dimension=1
//ff:what walkPackages — the TANGL package directories under root, split into those the walk keeps and those .tgignore leaves out
package tanglcli

import (
	"github.com/park-jun-woo/tangl/internal/tgignore"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
)

// walkPackages is the one directory walk of `tangl check <dir>` and `tangl
// gen <dir>`: every directory under root, root included, holding TANGL
// documents (registry.PackageDirs) is kept when the walk reaches it — it and
// every directory above it up to root are not ignored by ignoreRules(root)
// (tgignore.Dirs) — and excluded otherwise. Both lists keep the walk's
// lexical order.
func walkPackages(root string) (kept, excluded []string) {
	reached := make(map[string]bool)
	for _, d := range tgignore.Dirs(root, ignoreRules(root)) {
		reached[d] = true
	}
	for _, d := range registry.PackageDirs(root) {
		if reached[d] {
			kept = append(kept, d)
			continue
		}
		excluded = append(excluded, d)
	}
	return kept, excluded
}

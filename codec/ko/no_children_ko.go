//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what noChildrenKo — reject nested items under a statement that takes none
package ko

import "github.com/park-jun-woo/tangl/codec/scan"

// noChildrenKo returns an error at the first non-struck nested item when the
// statement owning children takes no nested body, or nil (struck children are
// comments). A silently ignored child would drop code.
func noChildrenKo(children []scan.Item, path string) error {
	for _, ch := range children {
		if !ch.Struck {
			return errAtKo(path, ch.No, "unexpected nested item: this statement takes no nested items: %q", ch.Text)
		}
	}
	return nil
}

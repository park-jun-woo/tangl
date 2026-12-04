//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what needChildrenKo — require at least one non-struck nested item under a body-bearing statement
package ko

import "github.com/park-jun-woo/tangl/codec/scan"

// needChildrenKo returns an error at line when children holds no non-struck
// item: struct definitions (field_decl+), endpoints (provides_body+), and
// internal triggers (internal_body+) need a body. what names the body kind.
func needChildrenKo(children []scan.Item, line int, what, path string) error {
	for _, ch := range children {
		if !ch.Struck {
			return nil
		}
	}
	return errAtKo(path, line, "expected at least one nested %s", what)
}

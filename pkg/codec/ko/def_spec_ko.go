//ff:func feature=tangl type=parser control=sequence
//ff:what defSpecKo — read a definition's tail after 뜻한다: none, or ', 타입 <심볼>' (defTailPatKo)
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// defSpecKo reads the tokens after a definition's 뜻한다: none yields no spec
// reference, ', 타입 <심볼>' (defTailPatKo) yields it, and anything else is
// trailing text (TGP-015).
func defSpecKo(tail []tokKo, line int, path string) (*ast.Ref, error) {
	if len(tail) == 0 {
		return nil, nil
	}
	caps, ok := matchPatternKo(defTailPatKo, tail)
	if !ok {
		return nil, errAtKo(path, line, diag.CodeTrailingText, "unexpected trailing text after '뜻한다': %q", tokensTextKo(tail))
	}
	ref := refOfTokKo(caps["spec"][0])
	return &ref, nil
}

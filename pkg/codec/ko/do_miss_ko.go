//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what doMissKo — the error for a do statement that matches no do form (old output form → TGP-020, else TGP-014)
package ko

import "github.com/park-jun-woo/tangl/pkg/diag"

// doMissKo reports a do statement that matches no do form. The retired output
// form '해서 맥락["k"] 에 이름 을 쓴다' is a removed form (TGP-020); anything else
// is a syntax error naming the one do form (TGP-014).
func doMissKo(toks []tokKo, line int, path string) error {
	for i, t := range toks {
		if t.Kind == tkWordKo && t.Text == "해서" && i+1 < len(toks) && toks[i+1].Kind == tkCtxKo {
			return errAtKo(path, line, diag.CodeRemovedForm, "the output form '해서 맥락[\"키\"] 에 이름 을 쓴다' is no longer accepted; write '해서 {이름: 맥락[\"키\"]} 에 쓴다'")
		}
	}
	return errAtKo(path, line, diag.CodeSyntax, "expected a do statement '[`C` 면 | `C` 이/가 아니면 | `C` 확신 N%% 이상이면] [한 번만] [{이름: 값} 로] `F` (한다 | 해서 {이름: 맥락[\"키\"]} 에 쓴다)', got %q", tokensTextKo(toks))
}

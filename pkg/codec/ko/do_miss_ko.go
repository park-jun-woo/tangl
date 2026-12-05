//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what doMissKo — the error for a do statement that matches no do form (old output form → TGP-020, gate after 아니면 → TGP-021, else TGP-014)
package ko

import "github.com/park-jun-woo/tangl/pkg/diag"

// doMissKo reports a do statement that matches no do form. The retired output
// form '해서 맥락["k"] 에 이름 을 쓴다' is a removed form (TGP-020); a 확신 gate
// right after a negated condition (`C` 이/가 아니면 확신 …) is a misplaced gate
// (TGP-021, as EN `unless` with a certainty clause); anything else is a
// syntax error naming the one do form (TGP-014).
func doMissKo(toks []tokKo, line int, path string) error {
	for i, t := range toks {
		if t.Kind == tkWordKo && t.Text == "해서" && i+1 < len(toks) && toks[i+1].Kind == tkCtxKo {
			return errAtKo(path, line, diag.CodeRemovedForm, "the output form '해서 맥락[\"키\"] 에 이름 을 쓴다' is no longer accepted; write '해서 {이름: 맥락[\"키\"]} 에 쓴다'")
		}
		if t.Kind == tkWordKo && t.Text == "아니면" && i+1 < len(toks) && toks[i+1].Kind == tkWordKo && toks[i+1].Text == "확신" {
			return errAtKo(path, line, diag.CodeGatePlace, "a 확신 gate cannot follow a negated condition (이/가 아니면)")
		}
	}
	return errAtKo(path, line, diag.CodeSyntax, "expected a do statement '[`C` 면 | `C` 이/가 아니면 | `C` 확신 N%% 이상이면] [한 번만] [{이름: 값} 로] `F` (한다 | 해서 {이름: 맥락[\"키\"]} 에 쓴다)', got %q", tokensTextKo(toks))
}

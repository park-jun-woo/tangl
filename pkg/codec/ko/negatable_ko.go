//ff:func feature=tangl type=parser control=sequence
//ff:what negatableKo — report whether a negated Compare has a one-line KO surface
package ko

import "github.com/park-jun-woo/tangl/pkg/ast"

// negatableKo reports whether Not{c} renders as one line: a bare boolean (`x` 이
// 아니고 / `x` 이 아닌) or an operator with a negated phrase in compareOpsKo (adn
// selects the 관형형 column). Anything else (e.g. not + 비어 있지 않음) needs the
// nested `다음이 아니면` form.
func negatableKo(c ast.Compare, adn bool) bool {
	if c.Op == "equals" && c.Value == "true" && c.Rhs == nil {
		return true
	}
	if adn {
		_, _, _, ok := compareKoAdnPhrase(c.Op, true)
		return ok
	}
	_, _, _, ok := compareKoPhrase(c.Op, true)
	return ok
}

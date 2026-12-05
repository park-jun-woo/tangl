//ff:func feature=tangl type=parser control=sequence
//ff:what leafCondKo — parse a leaf condition term by pattern: 이 아니고, 참이면, a comparison, or a bare boolean ending in 면/이면
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// leafCondKo parses a leaf condition term: a negated boolean path
// (notBoolPatKo, `x` 이 아니고), a host predicate (callPatKo, FUNC 가 참이면), a
// comparison (any text ending in a comparison phrase — parseCompareKo), or a
// bare boolean path closed by its 면/이면 (boolPatKo). A term that ends in
// none of these — `a` 는, `a` `b`, `a` 의 `b` without 면 — is no condition
// (TGP-014): a rule's condition always ends in a ~면 form.
func leafCondKo(text string, line int, path string) (ast.Expr, error) {
	toks, ok := tokenizeKo(text)
	if !ok {
		return nil, errAtKo(path, line, diag.CodeSyntax, "unclosed backtick, quote, brace, or bracket in %q", text)
	}
	if caps, ok := matchPatternKo(notBoolPatKo, toks); ok {
		return ast.Not{Term: boolCompareKo(stepsOfKo(caps["step"]))}, nil
	}
	if caps, ok := matchPatternKo(callPatKo, toks); ok {
		return ast.Call{Fn: refOfTokKo(caps["fn"][0])}, nil
	}
	if hasCompareSuffixKo(text) {
		return parseCompareKo(text, line, path)
	}
	if caps, ok := matchPatternKo(boolPatKo, toks); ok {
		return boolCompareKo(stepsOfKo(caps["step"])), nil
	}
	return nil, errAtKo(path, line, diag.CodeSyntax, "unrecognized condition %q: a condition ends in a ~면 form (`이름` 이면, `이름` 이 아니고, … 같으면, … 가 참이면, …)", text)
}

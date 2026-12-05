//ff:func feature=tangl type=parser control=sequence pattern=recursive
//ff:what existsTermKo — parse an `<operand> 중 `c` 가 …것이 있으면` exists term (one-line or 다음인 nested)
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// existsTermKo tries the exists lookahead: a source operand, the bare 중
// connective, and a backtick binder in immediate succession; any miss returns
// ok=false so the caller reads a leaf term. Once committed, the 것이 있으면 tail
// is required; a body of exactly 다음인 opens the nested condition list
// (condListKo), any other body is one attributive comparison
// (parseCompareAdnKo) and takes no nested items.
func existsTermKo(text string, children []scan.Item, line int, path string) (ast.Expr, bool, error) {
	src, rest, ok, err := parseOperandKo(text, line, path)
	if err != nil || !ok {
		return nil, false, nil
	}
	rest, ok = takeKeywordKo(rest, "중")
	if !ok {
		return nil, false, nil
	}
	binder, rest, ok := takeBacktick(rest)
	if !ok {
		return nil, false, nil
	}
	body, ok := takeSuffixKo(skipParticlesKo(rest), "것이 있으면")
	if !ok {
		return nil, true, errAtKo(path, line, diag.CodeSyntax, "expected '것이 있으면' to close the exists term in %q", text)
	}
	var cond ast.Expr
	if strings.TrimSpace(body) == "다음인" {
		cond, err = condListKo(children, line, path)
	} else if err = noChildrenKo(scan.Item{Text: text, No: line, Children: children}, path); err == nil {
		cond, err = parseCompareAdnKo(body, line, path)
	}
	if err != nil {
		return nil, true, err
	}
	return ast.Exists{Source: src, Binder: binder, Cond: cond}, true, nil
}

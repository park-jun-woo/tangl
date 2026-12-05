//ff:func feature=tangl type=parser control=selection
//ff:what ruleItemKo — parse one 규칙 entry: a host declaration, or '<조건> `n` 이다' / '다음이면 `n` 이다' by rulePatKo
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// ruleItemKo parses a 규칙 entry. An entry ending in 규칙이다 is a host
// declaration (hostRuleItemKo); otherwise rulePatKo splits it into the
// condition (read verbatim) and the rule name before 이다. A condition of
// exactly 다음이면 opens the nested condition list (condListKo); any other
// condition is one term (condItemKo) and takes no nested items.
func ruleItemKo(it scan.Item, path string) (ast.InlineRule, error) {
	if rule, ok, err := hostRuleItemKo(it, path); ok || err != nil {
		return rule, err
	}
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return ast.InlineRule{}, err
	}
	caps, ok := matchPatternKo(rulePatKo, toks)
	if !ok {
		return ast.InlineRule{}, formMissKo(toks, "이다", "<조건> `이름` 이다", it.No, path)
	}
	c := caps["cond"]
	var cond ast.Expr
	switch {
	case len(c) == 0:
		err = errAtKo(path, it.No, diag.CodeSyntax, "expected a condition before the rule name, got %q", it.Text)
	case it.Text[c[0].Off:c[len(c)-1].End] == "다음이면":
		cond, err = condListKo(it.Children, it.No, path)
	default:
		if err = noChildrenKo(it, path); err == nil {
			cond, err = condItemKo(it.Text[c[0].Off:c[len(c)-1].End], nil, it.No, path)
		}
	}
	if err != nil {
		return ast.InlineRule{}, err
	}
	return ast.InlineRule{Name: caps["name"][0].Parts[0], Cond: cond, Line: it.No}, nil
}

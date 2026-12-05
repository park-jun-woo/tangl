//ff:func feature=tangl type=parser control=sequence pattern=recursive
//ff:what condItemKo — parse one condition item: 다음 중 / 다음이 아니면 groups, exists, or a leaf term
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
)

// condItemKo parses one condition item: a 다음 중 group (ast.Either over the
// children), a 다음이 아니면 group (ast.Not over the children), an exists
// quantifier (existsTermKo), or — taking no children — a leaf term
// (leafCondKo).
func condItemKo(text string, children []scan.Item, line int, path string) (ast.Expr, error) {
	text = strings.TrimSpace(text)
	if rest, ok := takeKeywordKo(text, "다음 중"); ok && strings.TrimSpace(rest) == "" {
		inner, err := condListKo(children, line, path)
		return ast.Either{Terms: []ast.Expr{inner}}, err
	}
	if notListHeadKo(text) {
		inner, err := condListKo(children, line, path)
		return ast.Not{Term: inner}, err
	}
	if expr, ok, err := existsTermKo(text, children, line, path); ok || err != nil {
		return expr, err
	}
	if err := noChildrenKo(scan.Item{Text: text, No: line, Children: children}, path); err != nil {
		return nil, err
	}
	return leafCondKo(text, line, path)
}

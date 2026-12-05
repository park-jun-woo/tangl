//ff:func feature=tangl type=parser control=iteration dimension=1 pattern=recursive
//ff:what condListKo — parse a sibling condition list chained by 그리고/또는 (condItemKo per item)
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// condListKo parses a sibling list of condition items: the first item seeds
// the expression and each following one, prefixed with 그리고 or 또는, chains
// onto it as an ast.Logic. Struck items are comments and are skipped. line is
// the owning head's line, used when the list is empty.
func condListKo(items []scan.Item, line int, path string) (ast.Expr, error) {
	var result ast.Expr
	for _, it := range items {
		if it.Struck {
			continue
		}
		op, text, chained := takeCondPrefixKo(it.Text)
		if (result == nil) == chained {
			return nil, errAtKo(path, it.No, diag.CodeSyntax, "expected '그리고'/'또는' prefix on every condition but the first, got %q", it.Text)
		}
		term, err := condItemKo(text, it.Children, it.No, path)
		if err != nil {
			return nil, err
		}
		result = chainCondKo(result, op, term)
	}
	if result == nil {
		return nil, errAtKo(path, line, diag.CodeNestedItemsNeeded, "expected at least one nested condition item")
	}
	return result, nil
}

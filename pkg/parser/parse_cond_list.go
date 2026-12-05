//ff:func feature=tangl type=parser control=iteration dimension=1 pattern=recursive
//ff:what parseCondList — parse a sibling condition list, chained by and/or
package parser

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseCondList parses a sibling list of condition items: the first item is
// the seed expression, and each following item must be prefixed with "and"
// or "or", chaining onto the running result. parentLine is the line of the
// item that owns the list ("`r` when", "either", "not", "... satisfies"); an
// empty list is reported there.
func parseCondList(items []item, parentLine int, path string) (ast.Expr, error) {
	if len(items) == 0 {
		return nil, errAt(path, parentLine, diag.CodeNestedItemsNeeded, "expected at least one nested condition item")
	}
	result, err := parseCondTerm(items[0], path)
	if err != nil {
		return nil, err
	}
	for _, it := range items[1:] {
		op, text, ok := takeCondPrefix(it.Text)
		if !ok {
			return nil, errAt(path, it.Line, diag.CodeSyntax, "expected 'and'/'or' prefix, got %q", it.Text)
		}
		term, err := parseCondTerm(item{Text: text, Line: it.Line, Children: it.Children}, path)
		if err != nil {
			return nil, err
		}
		result = mergeLogic(result, op, term)
	}
	return result, nil
}

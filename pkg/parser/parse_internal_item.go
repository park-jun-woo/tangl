//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseInternalItem — parse one "on <event>" / "every <interval>" block
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// parseInternalItem parses on_decl / every_decl and their nested run/check
// declarations, collecting the errors of every child.
func parseInternalItem(it item, path string) (ast.Internal, error) {
	in, err := parseInternalHead(it, path)
	if err != nil {
		return ast.Internal{}, err
	}
	if len(it.Children) == 0 {
		return ast.Internal{}, errAt(path, it.Line, "%q needs at least one nested run `case` or check `case` item", it.Text)
	}
	var errs []error
	for _, child := range it.Children {
		errs = appendError(errs, requireOrderedBody(child, "internal", path))
		errs = appendError(errs, applyInternalChild(&in, child, path))
		errs = appendError(errs, rejectChildren(child, path))
	}
	return in, joinErrors(errs)
}

//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseEndpointItem — parse one "provides `name`" endpoint block
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseEndpointItem parses "provides `<name>`" and its nested required
// fields and run/check declarations, collecting the errors of every child.
func parseEndpointItem(it item, path string) (ast.Endpoint, error) {
	rest, ok := takeKeyword(it.Text, "provides")
	if !ok {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'provides `name`', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted endpoint name")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	if len(it.Children) == 0 {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeNestedItemsNeeded, "provides `%s` needs at least one nested item (`name` is required, or a do statement)", name)
	}
	ep := ast.Endpoint{Name: name, Line: it.Line, NameSpan: nameSpan}
	ep.Col, ep.EndLine, ep.EndCol = stmtPos(it)
	var errs []error
	for _, child := range it.Children {
		errs = appendError(errs, requireOrderedBody(child, "provides", path))
		errs = appendError(errs, rejectChildren(child, path))
		errs = appendError(errs, applyEndpointChild(&ep, child, path))
	}
	return ep, joinErrors(errs)
}

//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseCaseItem — parse one "in case of `name`" case block
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseCaseItem parses "in case of `<name>`" and dispatches its children to
// requires, node registrations, attack edges, or exec edges, preserving the
// document declaration order of exec edges (§실행 순서 결정론). Errors in
// the children are collected, so every bad child is reported.
func parseCaseItem(it item, path string) (ast.Case, error) {
	rest, ok := takeKeyword(it.Text, "in case of")
	if !ok {
		return ast.Case{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'in case of `name`', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Case{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted case name")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Case{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	c := ast.Case{Name: name, Line: it.Line, NameSpan: nameSpan}
	c.Col, c.EndLine, c.EndCol = stmtPos(it)
	var errs []error
	for _, child := range it.Children {
		errs = appendError(errs, requireOrderedBody(child, "case", path))
		errs = appendError(errs, applyCaseChild(&c, child, path))
		errs = appendError(errs, rejectChildren(child, path))
	}
	return c, joinErrors(errs)
}

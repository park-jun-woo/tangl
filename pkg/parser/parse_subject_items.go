//ff:func feature=tangl type=parser control=sequence
//ff:what parseSubjectItems — read the document and package names from the Subject section's single item
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseSubjectItems checks that the Subject section holds exactly one item
// without nested items and reads "this document is `<document>` of `<package>`"
// from it, returning a Document holding only the document name (Subject), the
// package name and their spans, and the span of the subject statement. The removed
// single-name form "this document is `<x>`" is TGP-020 pointing at the new form.
func parseSubjectItems(items []item, sec section, path string) (ast.Document, error) {
	if len(items) == 0 {
		return ast.Document{}, errAt(path, sec.HeaderLine, diag.CodeRequiredSection, "tangl:Subject requires 'this document is `name` of `package`'")
	}
	if len(items) > 1 {
		return ast.Document{}, errAt(path, items[1].Line, diag.CodeRequiredSection, "tangl:Subject takes exactly one item ('this document is `name` of `package`'), found another: %q", items[1].Text)
	}
	it := items[0]
	if err := rejectChildren(it, path); err != nil {
		return ast.Document{}, err
	}
	rest, ok := takeKeyword(it.Text, "this document is")
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'this document is `name` of `package`', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted document name")
	}
	if strings.TrimSpace(rest) == "" {
		return ast.Document{}, errAt(path, it.Line, diag.CodeRemovedForm, "the single-name subject 'this document is `%s`' was removed; write 'this document is `%s` of `<package>`'", name, name)
	}
	rest, ok = takeKeyword(rest, "of")
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	pkg, rest, pkgSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted package name after 'of'")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Document{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	col, endLine, endCol := stmtPos(it)
	stmt := ast.Span{Line: endLine, Col: col, EndLine: endLine, EndCol: endCol}
	return ast.Document{Subject: name, Package: pkg, SubjectSpan: stmt, PackageSpan: pkgSpan, SubjectNameSpan: nameSpan}, nil
}

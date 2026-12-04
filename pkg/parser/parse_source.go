//ff:func feature=tangl type=parser control=iteration dimension=1 pattern=error-collection
//ff:what ParseSource — parse TANGEUL v0.3 markdown source into a Document
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// ParseSource parses TANGEUL v0.3 markdown source (src) into an ast.Document.
// path is used only for error messages ("path:line: message"). A leading
// UTF-8 BOM is ignored. Section-structure errors (malformed headers, unknown,
// out-of-order or duplicate sections) stop parsing at once; item errors are
// collected across all sections and returned together, one "path:line:
// message" per line in source order.
func ParseSource(src, path string) (*ast.Document, error) {
	lines := maskFenceBodies(splitLines(strings.TrimPrefix(src, "\uFEFF")))
	secs, err := splitSections(lines, path)
	if err != nil {
		return nil, err
	}
	if err := checkSectionOrder(secs, path); err != nil {
		return nil, err
	}
	doc := &ast.Document{Path: path}
	var errs []error
	for _, sec := range secs {
		errs = appendError(errs, applySection(doc, sec, path))
	}
	if err := joinErrors(errs); err != nil {
		return nil, err
	}
	if err := checkRequiredSections(doc, secs, path); err != nil {
		return nil, err
	}
	return doc, nil
}

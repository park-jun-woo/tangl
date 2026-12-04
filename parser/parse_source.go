//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what ParseSource — parse TANGEUL v0.3 markdown source into a Document
package parser

import "github.com/park-jun-woo/tangl/ast"

// ParseSource parses TANGEUL v0.3 markdown source (src) into an ast.Document.
// path is used only for error messages ("path:line: message").
func ParseSource(src, path string) (*ast.Document, error) {
	lines := maskFenceBodies(splitLines(src))
	secs, err := splitSections(lines, path)
	if err != nil {
		return nil, err
	}
	if err := checkSectionOrder(secs, path); err != nil {
		return nil, err
	}
	doc := &ast.Document{Path: path}
	for _, sec := range secs {
		if err := applySection(doc, sec, path); err != nil {
			return nil, err
		}
	}
	if err := checkRequiredSections(doc, secs, path); err != nil {
		return nil, err
	}
	return doc, nil
}

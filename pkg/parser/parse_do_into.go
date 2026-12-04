//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoInto — parse a do edge's optional output clause 'into ctx["key"]'
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// parseDoInto parses the optional output clause of a do edge: the keyword
// "into" followed by a ctx reference ctx["key"] (parseCtxRef). Without "into"
// it returns nil and rest unchanged. The EN form names no function output, so
// the resulting DoOutput has an empty Name.
func parseDoInto(rest string, line int, path string) (*ast.DoOutput, string, error) {
	r, ok := takeKeyword(rest, "into")
	if !ok {
		return nil, rest, nil
	}
	key, r2, err := parseCtxRef(r, line, path)
	if err != nil {
		return nil, "", err
	}
	return &ast.DoOutput{Key: key}, r2, nil
}

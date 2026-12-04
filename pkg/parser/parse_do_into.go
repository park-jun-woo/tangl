//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoInto — parse a do edge's optional output clause 'into ctx["key"] as name'
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// parseDoInto parses the optional output clause of a do edge: the keyword
// "into", a ctx reference ctx["key"] or ctx["key"]["sub"] (parseCtxRef), the
// keyword "as", and the
// function output name (takeNameWord) — the output name is written to the key.
// Without "into" it returns nil and rest unchanged; "into" without the ctx
// reference or without "as <name>" is an error.
func parseDoInto(rest string, line int, path string) (*ast.DoOutput, string, error) {
	r, ok := takeKeyword(rest, "into")
	if !ok {
		return nil, rest, nil
	}
	key, sub, r, err := parseCtxRef(r, line, path)
	if err != nil {
		return nil, "", err
	}
	r, ok = takeKeyword(r, "as")
	if !ok {
		return nil, "", errAt(path, line, "expected 'as <output name>' after into ctx[%q]", key)
	}
	name, r, ok := takeNameWord(r)
	if !ok {
		return nil, "", errAt(path, line, "expected output name after 'as', got %q", r)
	}
	return &ast.DoOutput{Key: key, Sub: sub, Name: name}, r, nil
}

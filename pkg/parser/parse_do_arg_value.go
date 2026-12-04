//ff:func feature=tangl type=parser control=selection
//ff:what parseDoArgValue — parse a do argument value: ctx["key"]["sub"], a "string" literal, or bare decimal digits
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoArgValue parses the value of one do argument: a ctx reference
// ctx["key"] or ctx["key"]["sub"] (parseCtxRef), a double-quoted string literal
// (no escapes), or a number written as bare decimal digits. Any other literal
// (true/false/null, a sign, a decimal point) is not supported yet and is an
// error. It returns the argument without its Name, and the rest.
func parseDoArgValue(s string, line int, path string) (ast.DoArg, string, error) {
	s = trimStart(s)
	switch {
	case strings.HasPrefix(s, "ctx["):
		key, sub, rest, err := parseCtxRef(s, line, path)
		return ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}, rest, err
	case strings.HasPrefix(s, "\""):
		v, rest, ok := takeQuotedKey(s)
		if !ok {
			return ast.DoArg{}, "", errAt(path, line, "unterminated string literal in do arguments: %q", s)
		}
		return ast.DoArg{Kind: ast.StringArg, Value: v}, rest, nil
	default:
		digits := s[:len(s)-len(strings.TrimLeft(s, "0123456789"))]
		if digits == "" || strings.HasPrefix(s[len(digits):], ".") {
			return ast.DoArg{}, "", errAt(path, line, "unsupported do argument value %q (want ctx[\"key\"], a \"string\", or decimal digits)", s)
		}
		return ast.DoArg{Kind: ast.NumberArg, Value: digits}, s[len(digits):], nil
	}
}

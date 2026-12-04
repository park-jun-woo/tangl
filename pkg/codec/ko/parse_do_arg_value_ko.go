//ff:func feature=tangl type=parser control=selection
//ff:what parseDoArgValueKo — parse a do argument value: 맥락["키"]["키"], a "문자열" literal, or bare decimal digits
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoArgValueKo parses the value of one do argument: a ctx reference
// 맥락["key"] or 맥락["key"]["sub"] (parseCtxRefKo), a double-quoted string
// literal (no escapes), or a number written as bare decimal digits. Any other
// literal (true/false/null, a sign, a decimal point) is not supported yet and is
// an error. It returns the argument without its Name, and the rest.
func parseDoArgValueKo(s string, line int, path string) (ast.DoArg, string, error) {
	s = strings.TrimLeft(s, " \t")
	switch {
	case strings.HasPrefix(s, "맥락["):
		key, sub, rest, err := parseCtxRefKo(s, line, path)
		return ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}, rest, err
	case strings.HasPrefix(s, "\""):
		v, rest, ok := takeQuotedKo(s)
		if !ok {
			return ast.DoArg{}, "", errAtKo(path, line, "unterminated string literal in do arguments: %q", s)
		}
		return ast.DoArg{Kind: ast.StringArg, Value: v}, rest, nil
	default:
		digits := s[:len(s)-len(strings.TrimLeft(s, "0123456789"))]
		if digits == "" || strings.HasPrefix(s[len(digits):], ".") {
			return ast.DoArg{}, "", errAtKo(path, line, "unsupported do argument value %q (want 맥락[\"키\"], a \"문자열\", or decimal digits)", s)
		}
		return ast.DoArg{Kind: ast.NumberArg, Value: digits}, s[len(digits):], nil
	}
}

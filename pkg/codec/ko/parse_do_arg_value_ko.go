//ff:func feature=tangl type=parser control=selection
//ff:what parseDoArgValueKo — parse an argument value: 맥락["키"]["키"], a "문자열" literal, bare decimal digits, {이름: 값, …} or [값, …]
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoArgValueKo parses the value of one do or rule argument: a ctx
// reference 맥락["key"] or 맥락["key"]["sub"] (parseCtxRefKo), a double-quoted
// string literal (no escapes), a number written as bare decimal digits, a
// json-like object {name: value, …} (parseArgObjectKo) or array [value, …]
// (parseArgArrayKo). Objects and arrays nest to any depth and may be empty here;
// depth limits are validate's job. Any other literal (true/false/null, a sign, a
// decimal point) is not supported yet and is an error. It returns the argument
// without its Name, and the rest.
func parseDoArgValueKo(s string, line int, path string) (ast.DoArg, string, error) {
	s = strings.TrimLeft(s, " \t")
	switch {
	case strings.HasPrefix(s, "맥락["):
		key, sub, rest, err := parseCtxRefKo(s, line, path)
		return ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}, rest, err
	case strings.HasPrefix(s, "{"):
		items, rest, err := parseArgObjectKo(s, line, path)
		return ast.DoArg{Kind: ast.ObjectArg, Items: items}, rest, err
	case strings.HasPrefix(s, "["):
		items, rest, err := parseArgArrayKo(s, line, path)
		return ast.DoArg{Kind: ast.ArrayArg, Items: items}, rest, err
	case strings.HasPrefix(s, "\""):
		v, rest, ok := takeQuotedKo(s)
		if !ok {
			return ast.DoArg{}, "", errAtKo(path, line, "unterminated string literal in arguments: %q", s)
		}
		return ast.DoArg{Kind: ast.StringArg, Value: v}, rest, nil
	default:
		digits := s[:len(s)-len(strings.TrimLeft(s, "0123456789"))]
		if digits == "" || strings.HasPrefix(s[len(digits):], ".") {
			return ast.DoArg{}, "", errAtKo(path, line, "unsupported argument value %q (want 맥락[\"키\"], a \"문자열\", decimal digits, {…} or […])", s)
		}
		return ast.DoArg{Kind: ast.NumberArg, Value: digits}, s[len(digits):], nil
	}
}

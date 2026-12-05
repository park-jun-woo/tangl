//ff:func feature=tangl type=parser control=selection
//ff:what parseDoArgValue — parse an argument value: ctx["key"]["sub"], {…} object, […] array, or a JSON scalar (encoding/json)
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoArgValue parses the value of one do or rule argument: a ctx reference
// ctx["key"] or ctx["key"]["sub"] (parseCtxRef), a json-like object
// {name: value, …} (parseArgObject) or a json-like array [value, …]
// (parseArgArray), nested to any depth (depth limits are validate's job), or
// any JSON scalar — string, number, true/false, null — decoded by
// encoding/json (takeJSONScalar). It returns the argument without its Name, and the rest.
func parseDoArgValue(s string, line int, path string) (ast.DoArg, string, error) {
	s = trimStart(s)
	switch {
	case strings.HasPrefix(s, "ctx["):
		key, sub, rest, err := parseCtxRef(s, line, path)
		return ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}, rest, err
	case strings.HasPrefix(s, "{"):
		items, rest, err := parseArgObject(s[1:], line, path)
		return ast.DoArg{Kind: ast.ObjectArg, Items: items}, rest, err
	case strings.HasPrefix(s, "["):
		items, rest, err := parseArgArray(s[1:], line, path)
		return ast.DoArg{Kind: ast.ArrayArg, Items: items}, rest, err
	default:
		return takeJSONScalar(s, line, path)
	}
}

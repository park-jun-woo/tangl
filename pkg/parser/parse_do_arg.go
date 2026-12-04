//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoArg — parse one do argument 'name: value'
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoArg parses one named do argument at the start of s: an unquoted name
// (takeNameWord), ':', and a value (parseDoArgValue). It returns the argument
// and the text after its value.
func parseDoArg(s string, line int, path string) (ast.DoArg, string, error) {
	name, rest, ok := takeNameWord(s)
	if !ok {
		return ast.DoArg{}, "", errAt(path, line, "expected argument name in do arguments: %q", s)
	}
	rest, ok = strings.CutPrefix(trimStart(rest), ":")
	if !ok {
		return ast.DoArg{}, "", errAt(path, line, "expected ':' after do argument name %q", name)
	}
	kind, value, rest, err := parseDoArgValue(rest, line, path)
	if err != nil {
		return ast.DoArg{}, "", err
	}
	return ast.DoArg{Name: name, Kind: kind, Value: value}, rest, nil
}

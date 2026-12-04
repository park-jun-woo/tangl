//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoArgKo — parse one do argument 'name: value'
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoArgKo parses one named do argument at the start of s: an unquoted name
// (takeNameWordKo), ':', and a value (parseDoArgValueKo). It returns the
// argument and the text after its value.
func parseDoArgKo(s string, line int, path string) (ast.DoArg, string, error) {
	name, rest, ok := takeNameWordKo(s)
	if !ok {
		return ast.DoArg{}, "", errAtKo(path, line, "expected argument name in do arguments: %q", s)
	}
	rest, ok = strings.CutPrefix(strings.TrimLeft(rest, " \t"), ":")
	if !ok {
		return ast.DoArg{}, "", errAtKo(path, line, "expected ':' after do argument name %q", name)
	}
	kind, value, rest, err := parseDoArgValueKo(rest, line, path)
	if err != nil {
		return ast.DoArg{}, "", err
	}
	return ast.DoArg{Name: name, Kind: kind, Value: value}, rest, nil
}

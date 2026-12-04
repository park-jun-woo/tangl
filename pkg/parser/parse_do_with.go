//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseDoWith — parse a do edge's optional argument clause 'with {name: value, …}'
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoWith parses the optional argument clause of a do edge: the keyword
// "with" followed by '{', one or more `name: value` arguments (parseDoArg)
// joined by commas, and '}'. Without "with" it returns nil and rest unchanged.
// An empty block and a missing '{', ',' or '}' are errors. Duplicate names are
// left to validate.
func parseDoWith(rest string, line int, path string) ([]ast.DoArg, string, error) {
	r, ok := takeKeyword(rest, "with")
	if !ok {
		return nil, rest, nil
	}
	r, ok = strings.CutPrefix(trimStart(r), "{")
	if !ok {
		return nil, "", errAt(path, line, "expected '{' after 'with' in do edge, got %q", r)
	}
	var args []ast.DoArg
	for {
		a, r2, err := parseDoArg(r, line, path)
		if err != nil {
			return nil, "", err
		}
		args = append(args, a)
		r = trimStart(r2)
		if strings.HasPrefix(r, "}") {
			return args, r[1:], nil
		}
		if !strings.HasPrefix(r, ",") {
			return nil, "", errAt(path, line, "expected ',' or '}' in do arguments, got %q", r)
		}
		r = r[1:]
	}
}

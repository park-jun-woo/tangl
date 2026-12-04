//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseDoInputsKo — parse a do statement's argument block '{name: value, …} 로/으로' before the function ref
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoInputsKo parses the argument block of a do statement: '{', one or more
// `name: value` arguments (parseDoArgKo) joined by commas, '}', then 로/으로
// written attached to '}' or spaced. s must start (after spaces) with '{'. It
// returns the arguments in source order and the text after 로/으로, which must
// start the function ref. An empty block, a missing ',' or '}', and a missing
// 로/으로 are errors; the closing 로/으로 cannot be omitted because it separates
// the arguments from the ref. Duplicate names are left to validate.
func parseDoInputsKo(s string, line int, path string) ([]ast.DoArg, string, error) {
	rest := strings.TrimPrefix(strings.TrimLeft(s, " \t"), "{")
	var args []ast.DoArg
	for {
		a, r, err := parseDoArgKo(rest, line, path)
		if err != nil {
			return nil, "", err
		}
		args = append(args, a)
		rest = strings.TrimLeft(r, " \t")
		if strings.HasPrefix(rest, "}") {
			break
		}
		if !strings.HasPrefix(rest, ",") {
			return nil, "", errAtKo(path, line, "expected ',' or '}' in do arguments, got %q", rest)
		}
		rest = rest[1:]
	}
	rest = strings.TrimLeft(rest[1:], " \t")
	for _, j := range []string{"으로", "로"} {
		if r, ok := strings.CutPrefix(rest, j); ok && (r == "" || r[0] == ' ' || r[0] == '\t' || r[0] == '`') {
			return args, r, nil
		}
	}
	return nil, "", errAtKo(path, line, "expected 로/으로 after do arguments, got %q", rest)
}

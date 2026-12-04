//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what renderDoWith — render a do edge's ' with {name: value, …}' clause
package en

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoWith renders the do arguments as " with {name: value, …}" in source
// order, each value by renderDoArgValue, and "" when there are none. It inverts
// parser.parseDoWith.
func renderDoWith(args []ast.DoArg) (string, error) {
	if len(args) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(args))
	for _, a := range args {
		v, err := renderDoArgValue(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, a.Name+": "+v)
	}
	return " with {" + strings.Join(parts, ", ") + "}", nil
}

//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what renderDoArgsKo — render a do argument block '{name: value, …}'
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoArgsKo renders the do arguments as '{name: value, …}' in source order,
// each value by renderDoArgValueKo. It inverts parseDoInputsKo up to the
// closing brace.
func renderDoArgsKo(args []ast.DoArg) (string, error) {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		v, err := renderDoArgValueKo(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, a.Name+": "+v)
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}

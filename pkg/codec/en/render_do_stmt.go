//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what renderDoStmt — render a do edge as 'do F [once] [from "a", "b"] [into "k"] when `X` [gate]'
package en

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoStmt renders a do edge: "do", the function ref, once right after it,
// "from" with the input keys as double-quoted literals joined by ", ", "into"
// with the output key, "when `<node>`", then the certainty clause. A key holding
// '"' has no surface form and is an error. It inverts parseDoExec.
func renderDoStmt(e ast.Exec) (string, error) {
	for _, k := range append(append([]string{}, e.Args...), e.Output) {
		if strings.Contains(k, "\"") {
			return "", fmt.Errorf("en: do ctx key %q contains a double quote, which has no surface form", k)
		}
	}
	s := "do " + renderRef(*e.Func)
	if e.Once {
		s += " once"
	}
	if len(e.Args) > 0 {
		s += " from \"" + strings.Join(e.Args, "\", \"") + "\""
	}
	if e.Output != "" {
		s += " into \"" + e.Output + "\""
	}
	s += " when `" + e.Node + "`"
	if e.Certainty != nil {
		s += " " + renderCertainty(*e.Certainty)
	}
	return s, nil
}

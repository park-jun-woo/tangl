//ff:func feature=tangl type=parser control=selection
//ff:what renderDoTail — render a do edge's ' with {…}' and ' into ctx["k"] as name' clauses
package en

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoTail renders the clauses between a do edge's once and its when:
// renderDoWith's " with {…}" and " into ctx["key"] as name". It returns "" for a
// do edge with neither. An output without a name or with a key holding '"' has
// no surface form and is an error.
func renderDoTail(e ast.Exec) (string, error) {
	s, err := renderDoWith(e.Args)
	switch {
	case err != nil:
		return "", err
	case e.Output == nil:
		return s, nil
	case e.Output.Name == "":
		return "", fmt.Errorf("en: do output %q has no name, which the into … as form requires", e.Output.Key)
	case strings.Contains(e.Output.Key, "\""):
		return "", fmt.Errorf("en: do output key %q contains a double quote, which has no surface form", e.Output.Key)
	default:
		return s + " into ctx[\"" + e.Output.Key + "\"] as " + e.Output.Name, nil
	}
}

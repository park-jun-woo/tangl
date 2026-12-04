//ff:func feature=tangl type=parser control=sequence
//ff:what renderDoTail — render a do edge's ' with {…}' and ' into ctx["k"] as name' clauses
package en

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoTail renders the clauses between a do edge's once and its when:
// renderDoWith's " with {…}" and " into <ctx reference> as name" (renderCtxRef).
// It returns "" for a do edge with neither. An output without a name, or whose
// key has no surface form, is an error.
func renderDoTail(e ast.Exec) (string, error) {
	s, err := renderDoWith(e.Args)
	if err != nil || e.Output == nil {
		return s, err
	}
	if e.Output.Name == "" {
		return "", fmt.Errorf("en: do output %q has no name, which the into … as form requires", e.Output.Key)
	}
	ref, err := renderCtxRef(e.Output.Key, e.Output.Sub)
	if err != nil {
		return "", err
	}
	return s + " into " + ref + " as " + e.Output.Name, nil
}

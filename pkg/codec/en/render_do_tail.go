//ff:func feature=tangl type=parser control=selection
//ff:what renderDoTail — render a do edge's ' with {…}' and ' into ctx["k"]' clauses
package en

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoTail renders the clauses between a do edge's once and its when:
// renderDoWith's " with {…}" and " into ctx["key"]". It returns "" for a do edge
// with neither. The EN form names no function output, so an output carrying a
// Name (written by the KO surface) cannot round-trip and is an error rather than
// a silently nameless rendering; so is a key holding '"'.
func renderDoTail(e ast.Exec) (string, error) {
	s, err := renderDoWith(e.Args)
	switch {
	case err != nil:
		return "", err
	case e.Output == nil:
		return s, nil
	case e.Output.Name != "":
		return "", fmt.Errorf("en: do output %q is named %q, but the EN form has no output name", e.Output.Key, e.Output.Name)
	case strings.Contains(e.Output.Key, "\""):
		return "", fmt.Errorf("en: do output key %q contains a double quote, which has no surface form", e.Output.Key)
	default:
		return s + " into ctx[\"" + e.Output.Key + "\"]", nil
	}
}

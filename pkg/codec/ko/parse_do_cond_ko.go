//ff:func feature=tangl type=parser control=selection
//ff:what parseDoCondKo — parse a do edge's condition text (a bare 면 or a 확신 gate)
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoCondKo parses the condition text between the node and the rest of a do
// edge: a 확신 gate (parseCertaintyKo) yields its Certainty, particles only (the
// bare 면/이면) yield nil, and anything else is an error. Both the legacy 실행한다
// form and the do statement (한다/쓴다) share it.
func parseDoCondKo(condText string, line int, path string) (*ast.Certainty, error) {
	switch {
	case strings.Contains(condText, "확신"):
		return parseCertaintyKo(condText, line, path)
	case strings.TrimSpace(skipParticlesKo(condText)) != "":
		return nil, errAtKo(path, line, "unexpected condition text in do edge: %q", condText)
	default:
		return nil, nil
	}
}

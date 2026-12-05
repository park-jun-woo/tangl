//ff:func feature=tangl type=parser control=sequence
//ff:what renderDoStmtKo — render a do edge as '[`X` 면] [한 번만] [{이름: 값, …} 로] `F` (한다 | 해서 맥락["k"] 에 이름 을 쓴다)'
package ko

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoStmtKo renders a do edge as a do statement: its condition clause
// (doCondKo — none for an unconditional do), 한 번만 right after it, the argument block
// (renderDoArgsKo) followed by 로, the function ref, then 한다 — or, with an
// output, 해서 <맥락 참조> 에 <name> 을/를 쓴다 (renderCtxRefKo) (을/를 by the name's 받침, josaFor).
// Particles are spaced (the canonical spacing of §조사 정책). An output without
// a name has no surface form and is an error. It inverts parseDoExecKo.
func renderDoStmtKo(e ast.Exec) (string, error) {
	cond, err := doCondKo(e)
	if err != nil {
		return "", err
	}
	var parts []string
	if cond != "" {
		parts = append(parts, cond)
	}
	if e.Once {
		parts = append(parts, "한 번만")
	}
	if len(e.Args) > 0 {
		block, err := renderDoArgsKo(e.Args)
		if err != nil {
			return "", err
		}
		parts = append(parts, block, "로")
	}
	parts = append(parts, renderRefKo(*e.Func))
	if e.Output == nil {
		return strings.Join(append(parts, "한다"), " "), nil
	}
	if e.Output.Name == "" {
		return "", fmt.Errorf("ko: do output %q has no name, which the KO form requires", e.Output.Key)
	}
	ref, err := renderCtxRefKo(e.Output.Key, e.Output.Sub)
	if err != nil {
		return "", err
	}
	return strings.Join(append(parts, "해서", ref, "에", e.Output.Name,
		josaFor(e.Output.Name, "을", "를"), "쓴다"), " "), nil
}

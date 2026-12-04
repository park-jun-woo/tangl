//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what renderDoStmtKo — render a do edge as '`X` 면 [한 번만] ["a", "b" 로] `F` (한다 | 해서 "k" 에 쓴다)'
package ko

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoStmtKo renders a do edge as a do statement: the node, its condition (doCondKo), 한 번만 right after the
// condition, the input keys as double-quoted literals joined by ", " and closed
// by 로/으로 (받침 of the last key), the function ref, then 한다 — or, with an
// output, 해서 "k" 에 쓴다. Particles are spaced (the canonical spacing of §조사
// 정책). A key holding '"' has no surface form and is an error. It inverts
// parseDoStmtKo.
func renderDoStmtKo(e ast.Exec) (string, error) {
	cond, err := doCondKo(e)
	if err != nil {
		return "", err
	}
	parts := []string{"`" + e.Node + "`", cond}
	if e.Once {
		parts = append(parts, "한 번만")
	}
	keys := append(append([]string{}, e.Args...), e.Output)
	for _, k := range keys {
		if strings.Contains(k, "\"") {
			return "", fmt.Errorf("ko: do ctx key %q contains a double quote, which has no surface form", k)
		}
	}
	if len(e.Args) > 0 {
		parts = append(parts, "\""+strings.Join(e.Args, "\", \"")+"\"", josaFor(e.Args[len(e.Args)-1], "으로", "로"))
	}
	parts = append(parts, renderRefKo(*e.Func))
	if e.Output == "" {
		return strings.Join(append(parts, "한다"), " "), nil
	}
	return strings.Join(append(parts, "해서", "\""+e.Output+"\"", "에", "쓴다"), " "), nil
}

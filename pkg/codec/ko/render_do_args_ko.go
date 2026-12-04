//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what renderDoArgsKo — render a do edge's ctx-key argument list ' 을 `a`, `b` 로' (empty without arguments)
package ko

import "github.com/park-jun-woo/tangl/pkg/ast"

// renderDoArgsKo renders the argument list that follows the function ref of a do
// edge: " 을 `a`, `b` 로", with 을/를 selected by the 받침 of the function name and
// 로/으로 by the last argument, each particle spaced after its backtick name (the
// canonical spacing of §조사 정책). It returns "" for a do edge with no arguments,
// so the argument-free form renders exactly as before. It inverts parseDoArgsKo.
func renderDoArgsKo(e ast.Exec) string {
	if len(e.Args) == 0 {
		return ""
	}
	text := " " + josaFor(e.Func.Name, "을", "를") + " "
	for i, name := range e.Args {
		if i > 0 {
			text += ", "
		}
		text += "`" + name + "`"
	}
	return text + " " + josaFor(e.Args[len(e.Args)-1], "으로", "로")
}

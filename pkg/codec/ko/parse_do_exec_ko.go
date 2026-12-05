//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoExecKo — parse a do statement '`X` (면 | 가 아니면) [한 번만] [{이름: 값, …} 로] `F` (한다 | 해서 맥락["k"] 에 이름 을 쓴다)'
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoExecKo parses the body of a do statement whose verb (한다, or 쓴다 when
// write is true) was already consumed: the condition name `X`, its condition (a
// bare 면, a negated 이/가 아니면, or a 확신 gate, parseDoCondKo), an optional 한 번만/한번만, an optional
// named argument block `{name: value, …} 로` (parseDoInputsKo), the function
// ref, and — for 쓴다 only — the output tail `해서 맥락["k"] 에 name 을`
// (parseDoOutputKo). For 한다 only particles may follow the ref.
func parseDoExecKo(body string, write bool, line int, path string) (ast.Exec, error) {
	node, rest, ok := takeBacktick(body)
	if !ok {
		return ast.Exec{}, errAtKo(path, line, "expected backtick-quoted node name in do statement")
	}
	end := doCondEndKo(rest)
	if end < 0 {
		return ast.Exec{}, errAtKo(path, line, "expected function reference in do statement")
	}
	cert, unless, err := parseDoCondKo(rest[:end], line, path)
	if err != nil {
		return ast.Exec{}, err
	}
	rest, once := takeOnceKo(rest[end:])
	var args []ast.DoArg
	if strings.HasPrefix(strings.TrimLeft(rest, " \t"), "{") {
		if args, rest, err = parseDoInputsKo(rest, line, path); err != nil {
			return ast.Exec{}, err
		}
	}
	ref, tail, ok := parseRefKo(rest)
	if !ok {
		return ast.Exec{}, errAtKo(path, line, "expected function reference in do statement: %q", rest)
	}
	var out *ast.DoOutput
	if write {
		if out, err = parseDoOutputKo(tail, line, path); err != nil {
			return ast.Exec{}, err
		}
	} else if strings.TrimSpace(skipParticlesKo(tail)) != "" {
		return ast.Exec{}, errAtKo(path, line, "unexpected trailing text: %q", tail)
	}
	return ast.Exec{Kind: ast.DoExec, Func: &ref, Args: args, Output: out, Node: node, Unless: unless, Once: once, Certainty: cert, Line: line}, nil
}

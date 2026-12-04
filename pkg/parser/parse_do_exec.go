//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoExec — parse "FUNC_REF [once] [with {…}] [into ctx["k"]] when NAME [certainty_clause]"
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoExec parses do_edge (the "do" keyword already consumed by the caller):
// "do F [once] [with {name: value, …}] [into ctx["key"]] when `X` [gate]". once
// comes right after the function ref; the with clause carries named arguments
// (parseDoWith) and the into clause the output ctx key (parseDoInto).
func parseDoExec(rest string, line int, path string) (ast.Exec, bool, error) {
	ref, rest, ok := parseRef(rest)
	if !ok {
		return ast.Exec{}, true, errAt(path, line, "expected function reference after 'do'")
	}
	rest, once := takeKeyword(rest, "once")
	args, rest, err := parseDoWith(rest, line, path)
	if err != nil {
		return ast.Exec{}, true, err
	}
	out, rest, err := parseDoInto(rest, line, path)
	if err != nil {
		return ast.Exec{}, true, err
	}
	rest, ok = takeKeyword(rest, "when")
	if !ok {
		return ast.Exec{}, true, errAt(path, line, "expected 'when' in do edge")
	}
	node, rest, ok := takeBacktick(rest)
	if !ok {
		return ast.Exec{}, true, errAt(path, line, "expected backtick-quoted node name after 'when'")
	}
	var cert *ast.Certainty
	if rest = strings.TrimSpace(rest); rest != "" {
		if cert, err = parseCertaintyClause(rest, path, line); err != nil {
			return ast.Exec{}, true, err
		}
	}
	return ast.Exec{Kind: ast.DoExec, Func: &ref, Args: args, Output: out, Node: node, Once: once, Certainty: cert, Line: line}, true, nil
}

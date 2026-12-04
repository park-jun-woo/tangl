//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoExec — parse "FUNC_REF [once] when NAME [certainty_clause]"
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoExec parses do_edge (the "do" keyword already consumed by the caller):
// "do F [once] when `X` [gate]". The EN surface has no form for do arguments or
// an output yet, so anything else between the ref and "when" is an error.
func parseDoExec(rest string, line int, path string) (ast.Exec, bool, error) {
	ref, rest, ok := parseRef(rest)
	if !ok {
		return ast.Exec{}, true, errAt(path, line, "expected function reference after 'do'")
	}
	rest, once := takeKeyword(rest, "once")
	rest, ok = takeKeyword(rest, "when")
	if !ok {
		return ast.Exec{}, true, errAt(path, line, "expected 'when' in do edge (do arguments/output have no EN form yet)")
	}
	node, rest, ok := takeBacktick(rest)
	if !ok {
		return ast.Exec{}, true, errAt(path, line, "expected backtick-quoted node name after 'when'")
	}
	var cert *ast.Certainty
	if rest = strings.TrimSpace(rest); rest != "" {
		c, err := parseCertaintyClause(rest, path, line)
		if err != nil {
			return ast.Exec{}, true, err
		}
		cert = c
	}
	return ast.Exec{Kind: ast.DoExec, Func: &ref, Node: node, Once: once, Certainty: cert, Line: line}, true, nil
}

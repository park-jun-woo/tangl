//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoCond — parse a do statement's tail condition ('' | when CASE_REF [gate] | unless CASE_REF)
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseDoCond parses what follows a do statement's function ref, once, with and
// into clauses: nothing (an unconditional do, an empty case ref), "when `C`"
// with an optional certainty clause, or "unless `C`" (a negated condition,
// which takes no certainty clause). The case is a same-package `C` or
// `alias`.`C` of another TANGL package (parseRef).
func parseDoCond(rest string, line int, path string) (cond ast.Ref, unless bool, cert *ast.Certainty, err error) {
	if strings.TrimSpace(rest) == "" {
		return ast.Ref{}, false, nil, nil
	}
	rest, unless, err = takeDoCondKeyword(rest, line, path)
	if err != nil {
		return ast.Ref{}, false, nil, err
	}
	cond, rest, ok := parseRef(rest)
	if !ok {
		return ast.Ref{}, false, nil, errAt(path, line, diag.CodeSyntax, "expected backtick-quoted case after 'when'/'unless'")
	}
	if rest = strings.TrimSpace(rest); rest == "" {
		return cond, unless, nil, nil
	}
	if unless {
		return ast.Ref{}, false, nil, errAt(path, line, diag.CodeGatePlace, "a certainty clause cannot follow 'unless'")
	}
	cert, err = parseCertaintyClause(rest, path, line)
	return cond, false, cert, err
}

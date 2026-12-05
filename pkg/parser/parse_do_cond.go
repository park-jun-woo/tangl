//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoCond — parse a do statement's tail condition ('' | when NAME [gate] | unless NAME)
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoCond parses what follows a do statement's function ref, once, with and
// into clauses: nothing (an unconditional do, node ""), "when `C`" with an
// optional certainty clause, or "unless `C`" (a negated condition, which takes
// no certainty clause).
func parseDoCond(rest string, line int, path string) (node string, unless bool, cert *ast.Certainty, err error) {
	if strings.TrimSpace(rest) == "" {
		return "", false, nil, nil
	}
	rest, unless, err = takeDoCondKeyword(rest, line, path)
	if err != nil {
		return "", false, nil, err
	}
	node, rest, ok := takeBacktick(rest)
	if !ok {
		return "", false, nil, errAt(path, line, diag.CodeSyntax, "expected backtick-quoted node name after 'when'/'unless'")
	}
	if rest = strings.TrimSpace(rest); rest == "" {
		return node, unless, nil, nil
	}
	if unless {
		return "", false, nil, errAt(path, line, diag.CodeGatePlace, "a certainty clause cannot follow 'unless'")
	}
	cert, err = parseCertaintyClause(rest, path, line)
	return node, false, cert, err
}

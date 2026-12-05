//ff:func feature=tangl type=parser control=sequence
//ff:what matchRequireKo — match '`f` 는 필수다[, 타입 T]' against requirePatKo
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// matchRequireKo matches a require statement against requirePatKo:
// `f` 는 필수다[, 타입 T], T a built-in type word or a backtick reference
// (stored as "alias.Name"). Anything else around 필수다 is an error.
func matchRequireKo(toks []tokKo, it scan.Item, path string) (ast.Require, error) {
	caps, ok := matchPatternKo(requirePatKo, toks)
	if !ok {
		return ast.Require{}, errAtKo(path, it.No, diag.CodeSyntax, "expected '`이름` 은 필수다[, 타입 T]', got %q", tokensTextKo(toks))
	}
	req := ast.Require{Field: caps["field"][0].Parts[0], FieldSpan: tokSpanKo(it, caps["field"][0])}
	req.Line, req.Col, req.EndLine, req.EndCol = stmtPosKo(it)
	if t := caps["type"]; len(t) > 0 {
		req.Type = t[0].Text
		if t[0].Kind == tkNameKo {
			req.Type = strings.Join(t[0].Parts, ".")
		}
	}
	return req, nil
}

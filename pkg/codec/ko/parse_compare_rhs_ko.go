//ff:func feature=tangl type=parser control=sequence
//ff:what parseCompareRhsKo — parse a KO comparison's middle text as an operand Rhs or a literal Value
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseCompareRhsKo parses the middle text of a KO comparison (between the left
// operand and the peeled operator suffix) as the right side. After dropping its
// leading 조사, a right side that begins with an operand introducer (a backtick or
// 기준) becomes cmp.Rhs — with any residual bytes past the operand rejected as an
// error (a backtick literal-list abuse guard, mirroring the EN 우변 규범). Anything
// else is a literal: the value-less 비어 있음 operators take none, every other
// operator needs one (an `중 하나면` list via parseLiteralListKo, otherwise one
// parseLiteralKo value after trailing standalone particles and a flush 와/과 after
// a non-Hangul character are dropped). It is the KO mirror of
// parser.withCompareRhs, shared by the 서술형 and 관형형 parsers.
func parseCompareRhsKo(cmp ast.Compare, rhs string, line int, path string) (ast.Compare, error) {
	mid := strings.TrimSpace(skipParticlesKo(rhs))
	op, rest, ok, err := parseOperandKo(mid, line, path)
	if err != nil {
		return ast.Compare{}, err
	}
	if ok && strings.TrimSpace(skipParticlesKo(rest)) != "" {
		return ast.Compare{}, errAtKo(path, line, diag.CodeTrailingText, "unexpected trailing text after operand: %q", rest)
	}
	if ok {
		cmp.Rhs = op
		return cmp, nil
	}
	lit := stripAttachedParticleKo(trimTrailingParticleKo(mid), "과", "와", false)
	cmp.Value, err = compareLiteralKo(cmp.Op, lit, line, path)
	return cmp, err
}

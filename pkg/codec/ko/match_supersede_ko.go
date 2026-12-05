//ff:func feature=tangl type=parser control=sequence
//ff:what matchSupersedeKo — match '`X` 면 `Y` 배제한다' against supersedePatKo
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// matchSupersedeKo matches a supersede edge `X` 면 `Y` 배제한다: X (before the
// 면/이면 condition marker) supersedes Y.
func matchSupersedeKo(toks []tokKo, line int, path string) (ast.Supersede, error) {
	caps, ok := matchPatternKo(supersedePatKo, toks)
	if !ok {
		return ast.Supersede{}, errAtKo(path, line, diag.CodeSyntax, "expected '`X` 면 `Y` 배제한다', got %q", tokensTextKo(toks))
	}
	return ast.Supersede{Superseder: caps["superseder"][0].Parts[0], Superseded: caps["superseded"][0].Parts[0], Line: line}, nil
}

//ff:func feature=tangl type=parser control=sequence
//ff:what matchAttackKo — match '`Y` 면 `X` 무효다' or '`Y` 면 `X` 를 F의 세기로 공격한다'
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// matchAttackKo matches a defeat edge: `Y` 면 `X` 무효다 (attackPatKo, force
// omitted) or `Y` 면 `X` 를 F의 세기로 공격한다 (forceAttackPatKo, force
// recorded even when 1). The attacker comes first; the 면/이면 after it is the
// condition marker and cannot be omitted or replaced (`Y` 와 `X` 무효다 is no
// edge).
func matchAttackKo(toks []tokKo, line int, path string) (ast.Attack, error) {
	if caps, ok := matchPatternKo(attackPatKo, toks); ok {
		return ast.Attack{Attacker: caps["attacker"][0].Parts[0], Target: caps["target"][0].Parts[0], Line: line}, nil
	}
	caps, ok := matchPatternKo(forceAttackPatKo, toks)
	if !ok {
		return ast.Attack{}, errAtKo(path, line, diag.CodeSyntax, "expected '`Y` 면 `X` 무효다' or '`Y` 면 `X` 를 F의 세기로 공격한다', got %q", tokensTextKo(toks))
	}
	f, err := unitValueKo(caps["force"][0], "세기", line, path)
	return ast.Attack{Attacker: caps["attacker"][0].Parts[0], Target: caps["target"][0].Parts[0], Force: &f, Line: line}, err
}

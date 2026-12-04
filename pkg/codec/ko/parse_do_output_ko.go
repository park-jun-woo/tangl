//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoOutputKo — parse a do statement's output tail '해서 맥락["k"] 에 name 을' (쓴다 already consumed)
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// parseDoOutputKo parses what follows the function ref of a do statement that
// ends in 쓴다: 해서 (attached to the ref or spaced), a ctx reference 맥락["k"] or
// 맥락["k"]["sub"] (parseCtxRefKo), 에 (attached or spaced), the output name (takeNameWordKo), and
// 을/를 — spaced, or attached to the name (a name ending in 을/를 therefore
// cannot be written with the particle attached). All parts are required.
func parseDoOutputKo(tail string, line int, path string) (*ast.DoOutput, error) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(tail, " \t"), "해서")
	if !ok {
		return nil, errAtKo(path, line, "expected 해서 맥락[\"키\"] 에 <이름> 을 before 쓴다, got %q", tail)
	}
	key, sub, rest, err := parseCtxRefKo(rest, line, path)
	if err != nil {
		return nil, err
	}
	rest, ok = strings.CutPrefix(strings.TrimLeft(rest, " \t"), "에")
	if !ok || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		return nil, errAtKo(path, line, "expected 에 after the output ctx reference, got %q", rest)
	}
	name, rest, ok := takeNameWordKo(rest)
	if !ok {
		return nil, errAtKo(path, line, "expected output name after 에, got %q", rest)
	}
	if p := strings.TrimSpace(rest); p == "을" || p == "를" {
		return &ast.DoOutput{Key: key, Sub: sub, Name: name}, nil
	}
	if b, ok := trimObjectParticleKo(name); ok && strings.TrimSpace(rest) == "" {
		return &ast.DoOutput{Key: key, Sub: sub, Name: b}, nil
	}
	return nil, errAtKo(path, line, "expected 을/를 after the output name %q, got %q", name, rest)
}

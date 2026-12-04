//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoOutputKo — parse a do statement's output tail '해서 "k" 에' (쓴다 already consumed)
package ko

import "strings"

// parseDoOutputKo parses what follows the function ref of a do statement that
// ends in 쓴다: 해서 (attached to the ref or spaced), one double-quoted ctx key,
// then 에 (attached to the literal or spaced; 쓴다 was already stripped, so an 에
// written attached to 쓴다 arrives here as a trailing 에 too). All three parts are
// required; anything else is an error.
func parseDoOutputKo(tail string, line int, path string) (string, error) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(tail, " \t"), "해서")
	if !ok {
		return "", errAtKo(path, line, "expected 해서 \"key\" 에 before 쓴다, got %q", tail)
	}
	key, r, ok := takeQuotedKo(rest)
	if !ok {
		return "", errAtKo(path, line, "expected double-quoted output ctx key after 해서: %q", rest)
	}
	if strings.TrimSpace(r) != "에" {
		return "", errAtKo(path, line, "expected 에 after the output ctx key, got %q", r)
	}
	return key, nil
}

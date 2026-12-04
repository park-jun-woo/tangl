//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseDoArgsKo — parse a do edge's optional argument list '을/를 `a`, `b` 로/으로' after the function ref
package ko

import "strings"

// parseDoArgsKo parses what follows the function ref of a do edge: the optional
// argument list "을 `a`, `b` 로" (ctx key names, comma-separated backtick names).
// The list is opened by 을/를 — attached to the ref (“ `Sum`을 “) or spaced
// (“ `Sum` 을 “) — and closed by 로/으로, attached or spaced; both are required
// so a stray backtick after the ref (“ `F` `Z` “) stays an error. Without an
// argument list it returns nil and, as before, only particles may remain. A
// comma not followed by a backtick name, a missing 로/으로, or leftover text is
// an error.
func parseDoArgsKo(s string, line int, path string) ([]string, error) {
	rest := strings.TrimLeft(s, " \t")
	opened := false
	for _, j := range []string{"을", "를"} {
		if r := strings.TrimLeft(strings.TrimPrefix(rest, j), " \t"); strings.HasPrefix(rest, j) && strings.HasPrefix(r, "`") {
			rest, opened = r, true
			break
		}
	}
	if !opened {
		if r := skipParticlesKo(rest); strings.TrimSpace(r) != "" {
			return nil, errAtKo(path, line, "unexpected trailing text: %q", r)
		}
		return nil, nil
	}
	var args []string
	for {
		name, r, ok := takeBacktick(rest)
		if !ok {
			return nil, errAtKo(path, line, "expected backtick-quoted argument in do edge: %q", rest)
		}
		args = append(args, name)
		rest = strings.TrimLeft(r, " \t")
		if !strings.HasPrefix(rest, ",") {
			break
		}
		rest = rest[1:]
	}
	if rest != "로" && rest != "으로" {
		return nil, errAtKo(path, line, "expected 로/으로 after do arguments, got %q", rest)
	}
	return args, nil
}

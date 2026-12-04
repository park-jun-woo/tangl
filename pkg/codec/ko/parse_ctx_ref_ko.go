//ff:func feature=tangl type=parser control=sequence
//ff:what parseCtxRefKo — parse a top-level ctx reference '맥락["키"]'
package ko

import "strings"

// parseCtxRefKo parses a ctx reference 맥락["key"] at the start of s (after
// spaces/tabs): the word 맥락, '[', a double-quoted key (takeQuotedKo), and ']',
// written without inner spaces. Only a top-level key is supported, so a further
// '[' right after ']' is an error, and so is an empty key 맥락[""]. It returns the key and the text after ']'.
func parseCtxRefKo(s string, line int, path string) (string, string, error) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(s, " \t"), "맥락[")
	if !ok {
		return "", "", errAtKo(path, line, "expected 맥락[\"키\"] ctx reference, got %q", s)
	}
	key, rest, ok := takeQuotedKo(rest)
	if !ok || !strings.HasPrefix(rest, "]") {
		return "", "", errAtKo(path, line, "expected 맥락[\"키\"] ctx reference, got %q", s)
	}
	if key == "" {
		return "", "", errAtKo(path, line, "empty ctx key 맥락[\"\"] is not allowed")
	}
	rest = rest[1:]
	if strings.HasPrefix(rest, "[") {
		return "", "", errAtKo(path, line, "nested ctx path %q is not supported (only a top-level 맥락[\"키\"])", s)
	}
	return key, rest, nil
}

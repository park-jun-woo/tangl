//ff:func feature=tangl type=parser control=sequence
//ff:what parseCtxRef — parse a top-level ctx reference 'ctx["key"]'
package parser

import "strings"

// parseCtxRef parses a ctx reference ctx["key"] at the start of s (after
// spaces/tabs): the word ctx, '[', a double-quoted key (takeQuotedKey), and ']',
// written without inner spaces. Only a top-level key is supported, so a further
// '[' right after ']' is an error, and so is an empty key ctx[""]. It returns the key and the text after ']'.
func parseCtxRef(s string, line int, path string) (string, string, error) {
	rest, ok := strings.CutPrefix(trimStart(s), "ctx[")
	if !ok {
		return "", "", errAt(path, line, "expected ctx[\"key\"] reference, got %q", s)
	}
	key, rest, ok := takeQuotedKey(rest)
	if !ok || !strings.HasPrefix(rest, "]") {
		return "", "", errAt(path, line, "expected ctx[\"key\"] reference, got %q", s)
	}
	if key == "" {
		return "", "", errAt(path, line, "empty ctx key ctx[\"\"] is not allowed")
	}
	rest = rest[1:]
	if strings.HasPrefix(rest, "[") {
		return "", "", errAt(path, line, "nested ctx path %q is not supported (only a top-level ctx[\"key\"])", s)
	}
	return key, rest, nil
}

//ff:func feature=tangl type=parser control=sequence
//ff:what parseDoInto — parse a do edge's optional output clause 'into "k"'
package parser

// parseDoInto parses the optional output clause of a do edge: the keyword "into"
// followed by one double-quoted ctx key. Without "into" it returns "" and rest
// unchanged; "into" without a literal is an error.
func parseDoInto(rest string, line int, path string) (string, string, error) {
	r, ok := takeKeyword(rest, "into")
	if !ok {
		return "", rest, nil
	}
	key, r2, ok := takeQuotedKey(r)
	if !ok {
		return "", "", errAt(path, line, "expected double-quoted ctx key after 'into': %q", r)
	}
	return key, r2, nil
}

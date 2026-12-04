//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseDoFrom — parse a do edge's optional input clause 'from "a", "b"'
package parser

import "strings"

// parseDoFrom parses the optional input clause of a do edge: the keyword "from"
// followed by double-quoted ctx key names joined by commas. Without "from" it
// returns nil and rest unchanged. After "from" at least one literal is required,
// and a comma must be followed by another literal.
func parseDoFrom(rest string, line int, path string) ([]string, string, error) {
	r, ok := takeKeyword(rest, "from")
	if !ok {
		return nil, rest, nil
	}
	var keys []string
	for {
		key, r2, ok := takeQuotedKey(r)
		if !ok {
			return nil, "", errAt(path, line, "expected double-quoted ctx key in 'from' clause: %q", r)
		}
		keys = append(keys, key)
		r = trimStart(r2)
		if !strings.HasPrefix(r, ",") {
			return keys, r, nil
		}
		r = r[1:]
	}
}

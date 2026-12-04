//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseDoInputsKo — parse a do statement's input list '"a", "b" 로/으로' before the function ref
package ko

import "strings"

// parseDoInputsKo parses the input list of a do statement: double-quoted ctx key
// names joined by commas, closed by 로/으로 written attached to the last literal
// (“"money"로“) or spaced (“"money" 로“). s must start (after spaces) with '"'.
// It returns the keys in source order and the text after 로/으로, which must
// start the function ref. A comma not followed by a literal, an unterminated
// literal, or a missing 로/으로 is an error; unlike an ignored particle, the
// closing 로/으로 cannot be omitted because it separates the inputs from the ref.
func parseDoInputsKo(s string, line int, path string) ([]string, string, error) {
	rest := s
	var keys []string
	for {
		key, r, ok := takeQuotedKo(rest)
		if !ok {
			return nil, "", errAtKo(path, line, "expected double-quoted ctx key in do inputs: %q", rest)
		}
		keys = append(keys, key)
		rest = strings.TrimLeft(r, " \t")
		if !strings.HasPrefix(rest, ",") {
			break
		}
		rest = rest[1:]
	}
	for _, j := range []string{"으로", "로"} {
		if r, ok := strings.CutPrefix(rest, j); ok && (r == "" || r[0] == ' ' || r[0] == '\t' || r[0] == '`') {
			return keys, r, nil
		}
	}
	return nil, "", errAtKo(path, line, "expected 로/으로 after do inputs, got %q", rest)
}

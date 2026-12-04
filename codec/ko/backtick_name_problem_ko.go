//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what backtickNameProblemKo — describe the first malformed backtick name in a statement, or ""
package ko

import (
	"fmt"
	"strings"
	"unicode"
)

// backtickNameProblemKo scans text's backtick pairs and describes the first
// malformed name: an unbalanced backtick, an empty name, a name with leading
// or trailing whitespace, or a name holding a control character. It returns ""
// when every name is well formed (EN parity: names are exact identifiers).
func backtickNameProblemKo(text string) string {
	rest := text
	for {
		i := strings.IndexByte(rest, '`')
		if i < 0 {
			return ""
		}
		j := strings.IndexByte(rest[i+1:], '`')
		if j < 0 {
			return "unbalanced backtick"
		}
		name := rest[i+1 : i+1+j]
		rest = rest[i+1+j+1:]
		switch {
		case name == "":
			return "empty backtick name"
		case strings.TrimSpace(name) != name:
			return fmt.Sprintf("backtick name %q has leading or trailing whitespace", name)
		case strings.IndexFunc(name, unicode.IsControl) >= 0:
			return fmt.Sprintf("backtick name %q contains a control character", name)
		}
	}
}

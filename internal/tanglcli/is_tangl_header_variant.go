//ff:func feature=cli type=command control=sequence
//ff:what isTanglHeaderVariant — whether a trimmed line is a `#…tangl:` header spelled other than `## tangl:`
package tanglcli

import "strings"

// isTanglHeaderVariant reports whether the trimmed line t looks like a tangl
// section header written in a non-canonical form: any run of '#', optional
// whitespace, then "tangl" in any letter case, optional whitespace, and ':'
// (`##tangl:`, `### tangl:`, `# tangl:`, `## Tangl:`, `##  tangl:`, …). The
// canonical `## tangl:` form is checked by the caller first. Lines such as
// `#2 note` or `#tag` are not variants.
func isTanglHeaderVariant(t string) bool {
	rest := strings.TrimLeft(t, "#")
	if len(rest) == len(t) {
		return false
	}
	rest = strings.TrimSpace(rest)
	if len(rest) < len("tangl") || !strings.EqualFold(rest[:len("tangl")], "tangl") {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(rest[len("tangl"):]), ":")
}

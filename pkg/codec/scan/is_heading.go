//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what isHeading — report whether a line's text is a markdown ATX heading (1-6 `#` then space or end)
package scan

import "strings"

// isHeading reports whether text is a markdown ATX heading: one to six `#`
// followed by a space, a tab, or the end of the line. A heading closes a
// section's scope. A `#` line that is not a heading (`#tag`, `#2 note`,
// `#######`) does not close a section; inside one it is an unreadable line.
func isHeading(text string) bool {
	trimmed := strings.TrimSpace(text)
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return false
	}
	return n == len(trimmed) || trimmed[n] == ' ' || trimmed[n] == '\t'
}

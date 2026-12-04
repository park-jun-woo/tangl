//ff:func feature=tangl type=parser control=sequence
//ff:what malformedHeader — report whether a line looks like a tangl section header but is not `## tangl:<Name>`
package scan

import "strings"

// malformedHeader reports whether text is meant as a tangl section header but
// is not the exact `## tangl:<Name>` form: `##tangl:`, `### tangl:`, `# tangl:`,
// `## Tangl:`, `##  tangl:`, or `## tangl:` with an empty name. The test strips
// the leading `#` run and blanks and checks for a case-insensitive `tangl:`.
func malformedHeader(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	rest := strings.TrimLeft(strings.TrimLeft(trimmed, "#"), " \t")
	if !strings.HasPrefix(strings.ToLower(rest), "tangl") {
		return false
	}
	after := strings.TrimLeft(rest[len("tangl"):], " \t")
	if !strings.HasPrefix(after, ":") {
		return false
	}
	_, ok := sectionName(text)
	return !ok || !strings.HasPrefix(trimmed, "## tangl:")
}

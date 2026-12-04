//ff:func feature=tangl type=parser control=sequence
//ff:what isMalformedTanglHeader — detect a '#' line that looks like a tangl section header but is not `## tangl:<Name>`
package parser

import "strings"

// isMalformedTanglHeader reports whether line starts with '#' and, after the
// '#' run and blanks, reads "tangl:" in any letter case — e.g. "##tangl:X",
// "### tangl:X", "# tangl:X", "## Tangl:X", "##  tangl:X" or "## tangl:" with
// no name — while tanglSectionName rejects it. Such a line was meant as a
// section header; silently treating it as prose would drop the section.
func isMalformedTanglHeader(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	if _, ok := tanglSectionName(line); ok {
		return false
	}
	rest := strings.ToLower(strings.TrimLeft(strings.TrimLeft(trimmed, "#"), " \t"))
	if !strings.HasPrefix(rest, "tangl") {
		return false
	}
	return strings.HasPrefix(strings.TrimLeft(rest[len("tangl"):], " \t"), ":")
}

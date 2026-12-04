//ff:func feature=tangl type=parser control=sequence
//ff:what tanglSectionName — extract the section name from a `## tangl:X` heading
package parser

import "strings"

// tanglSectionName extracts the section name from a `## tangl:<Name>` heading
// line: a level-2 ATX heading whose text starts with exactly "tangl:" after a
// single space. It reports ok=false for any other heading or non-heading line
// (near-misses are reported by isMalformedTanglHeader).
func tanglSectionName(line string) (string, bool) {
	if headingLevel(line) != 2 {
		return "", false
	}
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "## tangl:") {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(trimmed, "## tangl:"))
	if name == "" {
		return "", false
	}
	return name, true
}

//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what tanglHeaderLocale — whether a markdown text is a TANGL document, and in which locale: ko for a Korean section header, else en
package registry

import (
	"strings"
	"unicode"
)

// tanglHeaderLocale reports the locale of the markdown text src as a TANGL
// document: "ko" when a `## tangl:` section header outside fenced code blocks
// (``` or ~~~) names its section in Korean (any non-ASCII letter, as
// `## tangl:주제`), "en" when there are such headers but none is Korean, and
// "" when there is none — the text is then not a TANGL document.
func tanglHeaderLocale(src []byte) string {
	locale := ""
	fenced := false
	for _, line := range strings.Split(string(src), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced = !fenced
			continue
		}
		name, isHeader := strings.CutPrefix(strings.TrimRight(line, "\r"), "## tangl:")
		if fenced || !isHeader {
			continue
		}
		if strings.IndexFunc(name, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
			return "ko"
		}
		locale = "en"
	}
	return locale
}

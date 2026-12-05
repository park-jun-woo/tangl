//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what entriesFromLines — reduce raw section lines to list-item entries, reporting every unreadable line
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

// entriesFromLines drops blank lines and records each list-item line's indent
// width, trimmed text, and 1-based file line number. Any other non-blank line
// is unreadable input inside a tangl section and is reported at its line.
func entriesFromLines(lines []string, lineOffset int, path string) ([]lineEntry, []error) {
	var entries []lineEntry
	var errs []error
	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, _, _, ok := parseItemLine(trimmed); !ok {
			errs = append(errs, errAt(path, lineOffset+i, diag.CodeUnreadableLine, "unreadable line in tangl section: %s: %q", nonItemLineReason(trimmed), trimmed))
			continue
		}
		entries = append(entries, lineEntry{Indent: lineIndent(raw), Text: trimmed, Line: lineOffset + i})
	}
	return entries, errs
}

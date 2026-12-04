//ff:func feature=tangl type=parser control=selection
//ff:what nonItemLineReason — explain why a non-blank, non-item line inside a tangl section is unreadable
package parser

import "strings"

// nonItemLineReason describes why trimmed (a non-blank line inside a tangl
// section that parseItemLine rejected) cannot be read. Every such line is an
// error: inside `## tangl:` sections only "- " / "N. " list items are code, and
// silently dropping anything else would lose statements.
func nonItemLineReason(trimmed string) string {
	switch {
	case isListMarkerLike(trimmed):
		return "unsupported list marker (use \"- \" or \"N. \" followed by a space)"
	case strings.HasPrefix(trimmed, "#"):
		return "not a heading ('#' must be followed by a space) and not a list item"
	case strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~"):
		return "fenced code block inside a tangl section (move it outside the section)"
	}
	return "not a list item (text inside a tangl section must be \"- \" or \"N. \" items)"
}

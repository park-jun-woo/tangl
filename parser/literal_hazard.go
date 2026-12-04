//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what literalHazard — explain why an unquoted comparison literal would silently swallow syntax
package parser

import "strings"

// literalHazard returns a reason when the unquoted part of a comparison
// literal holds an "and"/"or" word (a one-line rule head carries exactly one
// comparison, so "`a` equals 1 or 2" would otherwise compare against the
// string "1 or 2") or a backtick (a name inside a literal is never a name).
// Text inside double quotes is a string value and is exempt. "" means safe.
func literalHazard(literal string) string {
	bare := unquotedText(literal)
	for _, word := range strings.Fields(bare) {
		if word == "and" || word == "or" {
			return "contains '" + word + "' (one comparison per line: put further conditions in nested '- and …'/'- or …' items, or quote the literal)"
		}
	}
	if strings.Contains(bare, "`") {
		return "contains a backtick outside a quoted string (a literal cannot hold a name; quote it or use an operand)"
	}
	return ""
}

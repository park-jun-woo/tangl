//ff:func feature=tangl type=parser control=sequence
//ff:what parseSubjectSection — parse the tangl:Subject section's namespace
package parser

// parseSubjectSection parses "this document is `<namespace>`": exactly one
// item, without nested items. Line-level errors and the item check are
// reported together.
func parseSubjectSection(sec section, path string) (string, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	name, itemErr := parseSubjectItems(items, sec, path)
	return name, joinErrors(appendError(appendError(nil, err), itemErr))
}

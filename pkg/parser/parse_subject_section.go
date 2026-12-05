//ff:func feature=tangl type=parser control=sequence
//ff:what parseSubjectSection — parse the tangl:Subject section's document and package names
package parser

// parseSubjectSection parses "this document is `<document>` of `<package>`":
// exactly one item, without nested items, returning the document name and the
// package name. Line-level errors and the item check are reported together.
func parseSubjectSection(sec section, path string) (string, string, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	name, pkg, itemErr := parseSubjectItems(items, sec, path)
	return name, pkg, joinErrors(appendError(appendError(nil, err), itemErr))
}

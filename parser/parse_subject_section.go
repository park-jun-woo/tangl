//ff:func feature=tangl type=parser control=sequence
//ff:what parseSubjectSection — parse the tangl:Subject section's namespace
package parser

import "strings"

// parseSubjectSection parses "this document is `<namespace>`": exactly one
// item, without nested items.
func parseSubjectSection(sec section, path string) (string, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "", errAt(path, sec.HeaderLine, "tangl:Subject requires 'this document is `name`'")
	}
	if len(items) > 1 {
		return "", errAt(path, items[1].Line, "tangl:Subject takes exactly one item ('this document is `name`'), found another: %q", items[1].Text)
	}
	it := items[0]
	if err := rejectChildren(it, path); err != nil {
		return "", err
	}
	rest, ok := takeKeyword(it.Text, "this document is")
	if !ok {
		return "", errAt(path, it.Line, "expected 'this document is `name`', got %q", it.Text)
	}
	name, rest, ok := takeBacktick(rest)
	if !ok {
		return "", errAt(path, it.Line, "expected backtick-quoted subject name")
	}
	if strings.TrimSpace(rest) != "" {
		return "", errAt(path, it.Line, "unexpected trailing text: %q", rest)
	}
	return name, nil
}

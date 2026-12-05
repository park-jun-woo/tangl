//ff:func feature=tangl type=parser control=sequence
//ff:what parseSubjectItems — read the namespace from the Subject section's single item
package parser

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseSubjectItems checks that the Subject section holds exactly one item
// without nested items and reads "this document is `<namespace>`" from it.
func parseSubjectItems(items []item, sec section, path string) (string, error) {
	if len(items) == 0 {
		return "", errAt(path, sec.HeaderLine, diag.CodeRequiredSection, "tangl:Subject requires 'this document is `name`'")
	}
	if len(items) > 1 {
		return "", errAt(path, items[1].Line, diag.CodeRequiredSection, "tangl:Subject takes exactly one item ('this document is `name`'), found another: %q", items[1].Text)
	}
	it := items[0]
	if err := rejectChildren(it, path); err != nil {
		return "", err
	}
	rest, ok := takeKeyword(it.Text, "this document is")
	if !ok {
		return "", errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'this document is `name`', got %q", it.Text)
	}
	name, rest, ok := takeBacktick(rest)
	if !ok {
		return "", errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted subject name")
	}
	if strings.TrimSpace(rest) != "" {
		return "", errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	return name, nil
}

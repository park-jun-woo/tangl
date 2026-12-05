//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what parseLiteralListKo — parse an `중 하나면` value list into the canonical ", "-joined Value
package ko

import (
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

// parseLiteralListKo parses the comma list of an "is in" comparison: it splits
// outside quotes (splitLiteralListKo), parses each item as a literal
// (parseLiteralKo), and re-joins them with ", " — the AST Value form. An empty
// item, or a value containing a comma (which the joined Value cannot carry), is
// an error.
func parseLiteralListKo(raw string, line int, path string) (string, error) {
	parts := splitLiteralListKo(raw)
	items := make([]string, 0, len(parts))
	for _, p := range parts {
		v, err := parseLiteralKo(p, line, path)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(p) == "" || strings.Contains(v, ",") {
			return "", errAtKo(path, line, diag.CodeLiteral, "invalid list item %q in %q (items are non-empty and may not contain a comma)", strings.TrimSpace(p), raw)
		}
		items = append(items, v)
	}
	return strings.Join(items, ", "), nil
}

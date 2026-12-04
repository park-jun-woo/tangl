//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what renderLiteralListKo — render an `중 하나면` Value list item by item with renderLiteralKo
package ko

import "strings"

// renderLiteralListKo renders the ", "-joined Value of an "is in" comparison:
// each item through renderLiteralKo, re-joined with ", " — the inverse of
// parseLiteralListKo.
func renderLiteralListKo(value string) string {
	items := strings.Split(value, ", ")
	for i, it := range items {
		items[i] = renderLiteralKo(it)
	}
	return strings.Join(items, ", ")
}

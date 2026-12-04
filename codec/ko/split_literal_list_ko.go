//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what splitLiteralListKo — split an `중 하나면` value list on commas outside double quotes
package ko

// splitLiteralListKo splits raw on commas that sit outside double-quoted
// strings, so `"B,C", D` yields two items. Items are returned untrimmed.
func splitLiteralListKo(raw string) []string {
	var items []string
	inQuote := false
	start := 0
	for i := 0; i < len(raw); i++ {
		switch {
		case raw[i] == '"':
			inQuote = !inQuote
		case raw[i] == ',' && !inQuote:
			items = append(items, raw[start:i])
			start = i + 1
		}
	}
	return append(items, raw[start:])
}

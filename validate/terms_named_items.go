//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what termsNamedItems — a list of with / grounds terms as namedItems
package validate

// termsNamedItems returns every term in terms as a namedItem of the given
// kind at line.
func termsNamedItems(kind string, terms []string, line int) []namedItem {
	out := make([]namedItem, len(terms))
	for i, t := range terms {
		out[i] = namedItem{kind, t, line}
	}
	return out
}

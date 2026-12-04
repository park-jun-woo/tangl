//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what DetectNameCycle — exported deterministic cycle detector (sorted roots), for cross-package reuse
package validate

import "sort"

// DetectNameCycle is detectNameCycles exported for reuse outside this
// package (e.g. tangeul/registry's cross-document checking graph). With no
// declaration order available it walks the edge sources in sorted order, so
// the result is deterministic; every independent cycle is reported once, all
// joined into one error (nil when acyclic). It takes no Document, so exporting
// it does not weaken the "validate consumes only *ast.Document" contract.
func DetectNameCycle(path, label string, edges map[string][]string, lineOf func(string) int) error {
	order := make([]string, 0, len(edges))
	for n := range edges {
		order = append(order, n)
	}
	sort.Strings(order)
	return newMultiError(detectNameCycles(path, label, order, edges, lineOf))
}

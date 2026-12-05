//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what malformedHeaderErrors — report every line that looks like a tangl section header but is malformed
package parser

import "github.com/park-jun-woo/tangl/pkg/diag"

// malformedHeaderErrors returns one error per line that isMalformedTanglHeader
// flags, in line order, wherever it sits (inside or outside a section).
func malformedHeaderErrors(lines []string, path string) []error {
	var errs []error
	for i, line := range lines {
		if isMalformedTanglHeader(line) {
			errs = append(errs, errAt(path, i+1, diag.CodeSectionHeader, "malformed tangl section header %q: expected `## tangl:<Name>`", line))
		}
	}
	return errs
}

//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what sectionDiagsKo — structural diagnostics of one section: unread lines, ordered numbering, backtick names
package ko

import "github.com/park-jun-woo/tangl/codec/scan"

// sectionDiagsKo reports a section's structural problems independent of
// statement grammar: every non-blank line that is not a list item in the tree
// (scan.UnreadLines — except a malformed tangl header, reported once by Encode),
// ordered-list numbering gaps, and malformed backtick names.
func sectionDiagsKo(sec scan.Section, items []scan.Item, skip map[int]bool, path string) []error {
	var errs []error
	for _, ln := range scan.UnreadLines(sec.Lines, items) {
		if !skip[ln.No] {
			errs = append(errs, errAtKo(path, ln.No, "unrecognized line in tangl:%s (expected a `- ` or `N. ` list item at a consistent indent): %q", sec.Name, ln.Text))
		}
	}
	errs = append(errs, checkOrderedKo(items, path)...)
	return append(errs, checkNamesKo(items, path)...)
}

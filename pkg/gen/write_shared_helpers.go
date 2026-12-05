//ff:func feature=tangl type=codegen control=sequence
//ff:what writeSharedHelpers — writes the flag-gated tangl* rule helpers and the tanglCaseVerdict helper
package gen

import "strings"

// writeSharedHelpers writes every shared package-level tangl* helper f asks
// for: the rule evaluation helpers (writeRuleHelpers), then tanglCaseVerdict
// (writeCaseHelper) when f.NeedsCaseHelper. A one-document package writes them
// into its file; a package of several documents writes them once, into its
// helper file (renderHelperFile).
func writeSharedHelpers(w *strings.Builder, f genFlags) {
	writeRuleHelpers(w, f)
	if f.NeedsCaseHelper {
		writeCaseHelper(w)
	}
}

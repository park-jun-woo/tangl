//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestHelperNamesExport — every helper function writeRuleHelpers / writeCaseHelper can emit is listed
package gen

import (
	"strings"
	"testing"
)

func TestHelperNamesExport(t *testing.T) {
	var w strings.Builder
	writeRuleHelpers(&w, genFlags{NeedsCompareVal: true, NeedsCtxVal: true, NeedsSpecVal: true, NeedsWalk: true, NeedsAnd: true, NeedsOr: true, NeedsNot: true, NeedsAny: true, NeedsHolds: true})
	writeCaseHelper(&w)
	out := w.String()
	names := HelperNames()
	for _, n := range names {
		if !strings.Contains(out, "func "+n+"(") {
			t.Errorf("HelperNames lists %q, which gen never emits", n)
		}
	}
	if got := strings.Count(out, "\nfunc ") + 1; got != len(names) {
		t.Errorf("gen emits %d helper funcs, HelperNames lists %d", got, len(names))
	}
}

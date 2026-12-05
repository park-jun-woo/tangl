//ff:func feature=tangl type=codegen control=sequence
//ff:what TestWriteSharedHelpers — rule helpers by flag, tanglCaseVerdict only with NeedsCaseHelper
package gen

import (
	"strings"
	"testing"
)

func TestWriteSharedHelpers(t *testing.T) {
	var w strings.Builder
	writeSharedHelpers(&w, genFlags{NeedsAnd: true})
	if got := w.String(); !strings.Contains(got, "func tanglAnd(") || strings.Contains(got, "tanglCaseVerdict") {
		t.Errorf("rule helper only: %q", got)
	}
	w.Reset()
	writeSharedHelpers(&w, genFlags{NeedsCaseHelper: true})
	if got := w.String(); !strings.HasPrefix(got, "func tanglCaseVerdict(") {
		t.Errorf("case helper: %q", got)
	}
}

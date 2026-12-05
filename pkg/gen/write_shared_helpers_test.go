//ff:func feature=tangl type=codegen control=sequence
//ff:what TestWriteSharedHelpers — tanglCaseVerdict only with NeedsCaseHelper
package gen

import (
	"strings"
	"testing"
)

func TestWriteSharedHelpers(t *testing.T) {
	var w strings.Builder
	writeSharedHelpers(&w, genFlags{NeedsTangl: true, NeedsTime: true})
	if got := w.String(); got != "" {
		t.Errorf("no helper: %q", got)
	}
	w.Reset()
	writeSharedHelpers(&w, genFlags{NeedsCaseHelper: true})
	if got := w.String(); !strings.HasPrefix(got, "func tanglCaseVerdict(") {
		t.Errorf("case helper: %q", got)
	}
}

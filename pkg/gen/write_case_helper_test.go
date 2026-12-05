//ff:func feature=tangl type=codegen control=sequence
//ff:what TestWriteCaseHelper — tests writeCaseHelper emits the tanglCaseVerdict helper source
package gen

import (
	"strings"
	"testing"
)

func TestWriteCaseHelper(t *testing.T) {
	var w strings.Builder
	writeCaseHelper(&w)
	got := w.String()
	if !strings.Contains(got, "func tanglCaseVerdict(g *toulmin.Graph, ctx toulmin.Context) (float64, []toulmin.EvalResult, error) {") {
		t.Errorf("expected helper function signature, got %q", got)
	}
	if !strings.Contains(got, "v := -1.0") {
		t.Errorf("expected verdict check, got %q", got)
	}
}

//ff:func feature=tangl type=codegen control=sequence
//ff:what TestRenderInternalEvery — tests renderInternalEvery for valid/unsupported interval and with/without until branches
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRenderInternalEvery(t *testing.T) {
	t.Run("valid interval without until", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.EveryTick, Interval: "30s", Runs: []string{"caseA"}}
		if err := renderInternalEvery(&w, in, 0); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, `interval: "30s"`) {
			t.Errorf("expected valid interval comment: %q", out)
		}
		if strings.Contains(out, "Graph.Evaluate(ctx)") {
			t.Errorf("unexpected until guard when Until is empty: %q", out)
		}
	})

	t.Run("unsupported interval is an error, not a 24h fallback", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.EveryTick, Interval: "7:00", Checks: []string{"caseB"}, Line: 12}
		err := renderInternalEvery(&w, in, 1)
		if err == nil || !strings.Contains(err.Error(), `gen: internal line 12: unsupported interval "7:00"`) {
			t.Fatalf("err = %v, want unsupported interval error", err)
		}
		if w.Len() != 0 {
			t.Errorf("expected nothing written on error, got %q", w.String())
		}
	})

	t.Run("with until emits termination guard", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.EveryTick, Interval: "1m", Runs: []string{"caseA"}, Until: "doneCase"}
		if err := renderInternalEvery(&w, in, 2); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, "doneCaseGraph.Evaluate(ctx)") {
			t.Errorf("expected until guard evaluate call: %q", out)
		}
		if !strings.Contains(out, "if err == nil && tanglCaseActive(results) {") {
			t.Errorf("expected until guard condition: %q", out)
		}
	})
}

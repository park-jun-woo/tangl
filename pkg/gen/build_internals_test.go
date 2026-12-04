//ff:func feature=tangl type=codegen control=sequence
//ff:what TestBuildInternals — tests buildInternals for EveryTick and OnEvent branches, an unsupported interval error, plus empty list
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestBuildInternals(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var w strings.Builder
		if err := buildInternals(&w, &ast.Document{}); err != nil || w.String() != "" {
			t.Errorf("expected no output, got %q, %v", w.String(), err)
		}
	})

	t.Run("every and on", func(t *testing.T) {
		doc := &ast.Document{
			Internals: []ast.Internal{
				{Kind: ast.EveryTick, Interval: "30s"},
				{Kind: ast.OnEvent, Event: "start"},
			},
		}
		var w strings.Builder
		if err := buildInternals(&w, doc); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, "ticker := time.NewTicker") {
			t.Errorf("expected every-tick runner rendered, got:\n%s", out)
		}
		if !strings.Contains(out, `handles the "start" event`) {
			t.Errorf("expected on-event handler rendered, got:\n%s", out)
		}
	})

	t.Run("unsupported interval", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "garbage"}}}
		var w strings.Builder
		if err := buildInternals(&w, doc); err == nil || !strings.Contains(err.Error(), "unsupported interval") {
			t.Errorf("err = %v, want unsupported interval", err)
		}
	})
}

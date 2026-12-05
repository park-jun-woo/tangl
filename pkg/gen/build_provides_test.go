//ff:func feature=tangl type=codegen control=sequence
//ff:what TestBuildProvides — tests buildProvides for empty and non-empty Provides lists and the provides-do error
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestBuildProvides(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		gc := &genContext{Doc: &ast.Document{}}
		var w strings.Builder
		if err := buildProvides(&w, gc); err != nil {
			t.Fatal(err)
		}
		if w.String() != "" {
			t.Errorf("expected no output, got %q", w.String())
		}
	})

	t.Run("non-empty", func(t *testing.T) {
		gc := &genContext{
			Doc: &ast.Document{
				Provides: []ast.Endpoint{
					{Name: "endpoint one", Runs: []string{"case one"}},
				},
			},
		}
		var w strings.Builder
		if err := buildProvides(&w, gc); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, "func EndpointOne") {
			t.Errorf("expected endpoint rendered, got:\n%s", out)
		}
	})

	t.Run("do statements stop before the endpoint is rendered", func(t *testing.T) {
		gc := &genContext{
			Doc: &ast.Document{
				Provides: []ast.Endpoint{
					{Name: "first", Runs: []string{"case one"}},
					{Name: "second", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "case one", Line: 12}}},
				},
			},
		}
		var w strings.Builder
		err := buildProvides(&w, gc)
		if err == nil || !strings.Contains(err.Error(), `gen: provides "second" line 12: do statements in a provides body are not supported yet`) {
			t.Fatalf("err = %v, want the provides-do error", err)
		}
		if out := w.String(); !strings.Contains(out, "func First") || strings.Contains(out, "func Second") {
			t.Errorf("want only the first endpoint rendered, got:\n%s", out)
		}
	})
}

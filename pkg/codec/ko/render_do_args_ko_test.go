//ff:func feature=tangl type=parser control=sequence
//ff:what TestRenderDoArgsKo — source-order block rendering and error propagation
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoArgsKo checks that renderDoArgsKo keeps source order with ", "
// separators and propagates a value error.
func TestRenderDoArgsKo(t *testing.T) {
	got, err := renderDoArgsKo([]ast.DoArg{{Name: "b", Kind: ast.NumberArg, Value: "1"}, {Name: "a", Kind: ast.CtxArg, Value: "a"}})
	if err != nil || got != "{b: 1, a: 맥락[\"a\"]}" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := renderDoArgsKo([]ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "x"}}); err == nil {
		t.Error("expected error")
	}
}

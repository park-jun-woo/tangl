//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderDoArgValueKo — each value kind, and quote, non-digit number, and unknown-kind errors
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoArgValueKo checks the three renderings and that a quote in a ctx
// key or string, a number that is not plain digits, and an unknown kind are
// errors.
func TestRenderDoArgValueKo(t *testing.T) {
	ok := map[ast.DoArg]string{
		{Name: "a", Kind: ast.CtxArg, Value: "k"}:            "맥락[\"k\"]",
		{Name: "a", Kind: ast.StringArg, Value: "s"}:         "\"s\"",
		{Name: "a", Kind: ast.NumberArg, Value: "12"}:        "12",
		{Name: "a", Kind: ast.CtxArg, Value: "u", Sub: "id"}: "맥락[\"u\"][\"id\"]",
	}
	for a, want := range ok {
		if got, err := renderDoArgValueKo(a); err != nil || got != want {
			t.Errorf("%+v = %q, %v", a, got, err)
		}
	}
	for _, a := range []ast.DoArg{
		{Name: "a", Kind: ast.CtxArg, Value: "k\""},
		{Name: "a", Kind: ast.StringArg, Value: "\""},
		{Name: "a", Kind: ast.NumberArg, Value: "-1"},
		{Name: "a", Kind: ast.NumberArg, Value: ""},
		{Name: "a", Kind: "bool", Value: "true"},
		{Name: "a", Kind: ast.CtxArg, Value: ""},
		{Name: "a", Kind: ast.StringArg, Value: "s", Sub: "x"},
	} {
		if _, err := renderDoArgValueKo(a); err == nil {
			t.Errorf("%+v: expected error", a)
		}
	}
}

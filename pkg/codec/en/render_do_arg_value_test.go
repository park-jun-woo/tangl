//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderDoArgValue — each value kind, and quote, non-digit number, and unknown-kind errors
package en

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoArgValue checks the three renderings and that a quote in a ctx
// key or string, a number that is not plain digits, and an unknown kind are
// errors.
func TestRenderDoArgValue(t *testing.T) {
	ok := map[ast.DoArg]string{
		{Name: "a", Kind: ast.CtxArg, Value: "k"}:            "ctx[\"k\"]",
		{Name: "a", Kind: ast.StringArg, Value: "s"}:         "\"s\"",
		{Name: "a", Kind: ast.NumberArg, Value: "12"}:        "12",
		{Name: "a", Kind: ast.CtxArg, Value: "u", Sub: "id"}: "ctx[\"u\"][\"id\"]",
	}
	for a, want := range ok {
		if got, err := renderDoArgValue(a); err != nil || got != want {
			t.Errorf("%+v = %q, %v", a, got, err)
		}
	}
	for _, a := range []ast.DoArg{
		{Name: "a", Kind: ast.CtxArg, Value: "k\""},
		{Name: "a", Kind: ast.StringArg, Value: "\""},
		{Name: "a", Kind: ast.NumberArg, Value: "-1"},
		{Name: "a", Kind: "bool", Value: "true"},
		{Name: "a", Kind: ast.CtxArg, Value: ""},
		{Name: "a", Kind: ast.StringArg, Value: "s", Sub: "x"},
	} {
		if _, err := renderDoArgValue(a); err == nil {
			t.Errorf("%+v: expected error", a)
		}
	}
}

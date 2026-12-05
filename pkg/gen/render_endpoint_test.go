//ff:func feature=tangl type=codegen control=sequence
//ff:what TestRenderEndpoint — renderEndpoint writes an exported do func running requires and do statements in written order
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRenderEndpoint(t *testing.T) {
	t.Run("empty endpoint is a do func returning nil", func(t *testing.T) {
		var w strings.Builder
		renderEndpoint(&w, "s", ast.Endpoint{Name: "empty endpoint"}, true)
		want := "func EmptyEndpoint(ctx toulmin.Context, specs toulmin.Specs) error {\n\treturn nil\n}\n\n"
		if got := w.String(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("requires and dos interleave by line", func(t *testing.T) {
		var w strings.Builder
		ep := ast.Endpoint{
			Name:     "pay",
			Requires: []ast.Require{{Field: "amount", Line: 2}, {Field: "card", Line: 4}},
			Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "charge"}, Node: "can pay", Once: true, Line: 3},
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}, Node: "can pay", Unless: true, Line: 5},
			},
		}
		renderEndpoint(&w, "shop", ep, false)
		want := "func Pay(ctx toulmin.Context, specs toulmin.Specs) error {\n" +
			"\tif err := tangl.Required(ctx, \"amount\"); err != nil {\n\t\treturn err\n\t}\n" +
			"\tcanPayVerdict, _, err := tanglCaseVerdict(canPayGraph, ctx)\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tif canPayVerdict > 0 {\n" +
			"\t\tif !tangl.OnceDone(ctx, \"once:shop.pay#0\") {\n" +
			"\t\t\tif err := bank.Charge(ctx, nil); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n" +
			"\t\t\ttangl.OnceMark(ctx, \"once:shop.pay#0\")\n\t\t}\n\t}\n" +
			"\tif err := tangl.Required(ctx, \"card\"); err != nil {\n\t\treturn err\n\t}\n" +
			"\tif canPayVerdict <= 0 {\n" +
			"\t\tif err := errorpkg.Response(ctx, nil); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n" +
			"\treturn nil\n}\n\n"
		if got := w.String(); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

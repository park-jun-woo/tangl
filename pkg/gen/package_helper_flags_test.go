//ff:func feature=tangl type=codegen control=sequence
//ff:what TestPackageHelperFlags — the helper flags of several documents are the union of what their rules, cases and until clauses need
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestPackageHelperFlags(t *testing.T) {
	if f := packageHelperFlags(nil); f != (genFlags{}) {
		t.Errorf("no documents: %+v", f)
	}
	rules := &ast.Document{Rules: []ast.InlineRule{{Name: "r", Cond: ast.Not{Term: ast.Compare{Field: "x", Op: "is empty"}}}}}
	until := &ast.Document{Internals: []ast.Internal{{Kind: ast.OnEvent, Until: "done"}}}
	f := packageHelperFlags([]*ast.Document{rules, until})
	if !f.NeedsNot || !f.NeedsCompareVal || !f.NeedsCaseHelper || f.NeedsAny {
		t.Errorf("union: %+v", f)
	}
	cases := &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	if f := packageHelperFlags([]*ast.Document{cases}); !f.NeedsCaseHelper || f.NeedsCompareVal {
		t.Errorf("cases only: %+v", f)
	}
}
